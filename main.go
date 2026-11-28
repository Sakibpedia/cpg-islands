package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
)

var (
	_ = bufio.NewScanner
	_ = json.Marshal
	_ = math.Max
	_ = sort.Strings
	_ = strconv.Itoa
)

type Fasta struct {
	ID  string `json:"id"`
	Seq string `json:"sequence"`
}

func readFasta(path string) ([]Fasta, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []Fasta
	var current *Fasta
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, ">") {
			out = append(out, Fasta{ID: strings.TrimSpace(line[1:])})
			current = &out[len(out)-1]
			continue
		}
		if current != nil && line != "" {
			current.Seq += strings.ToUpper(line)
		}
	}
	return out, scanner.Err()
}

func firstSeq(path string) (Fasta, error) {
	items, err := readFasta(path)
	if err != nil {
		return Fasta{}, err
	}
	if len(items) == 0 {
		return Fasta{}, fmt.Errorf("no sequences in %s", path)
	}
	return items[0], nil
}

func emit(v any) {
	b, _ := json.MarshalIndent(v, "", "  ")
	fmt.Println(string(b))
}

func die(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func usage(tool string) {
	fmt.Printf("usage: %s <input.fasta>\n", tool)
	os.Exit(2)
}

type Island struct {
	Start int     `json:"start"`
	End   int     `json:"end"`
	GC    float64 `json:"gc_percent"`
	Ratio float64 `json:"cpg_obs_exp"`
}

func islands(seq string, window, minLength int) []Island {
	seq = strings.ToUpper(seq)
	cg := 0
	for i := 0; i+1 < len(seq); i++ {
		if seq[i] == 'C' && seq[i+1] == 'G' {
			cg++
		}
	}
	expected := float64(len(seq)) / 16.0
	out := []Island{}
	for i := 0; i+window <= len(seq); i++ {
		part := seq[i : i+window]
		gcCount := strings.Count(part, "G") + strings.Count(part, "C")
		gc := float64(gcCount) / float64(window)
		cpg := 0
		for j := 0; j+1 < len(part); j++ {
			if part[j] == 'C' && part[j+1] == 'G' {
				cpg++
			}
		}
		ratio := float64(cpg) / math.Max(expected*float64(window)/float64(len(seq)), 1e-9)
		if gc >= 0.5 && ratio >= 0.6 && window >= minLength {
			out = append(out, Island{i + 1, i + window, gc * 100, ratio})
		}
	}
	return out
}

func main() {
	if len(os.Args) < 2 {
		usage("cpg-islands")
	}
	rec, err := firstSeq(os.Args[1]); die(err)
	emit(islands(rec.Seq, 200, 200))
}
