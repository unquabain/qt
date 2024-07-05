package data

import (
	"bufio"
	"bytes"
	_ "embed"
	"sort"
)

//go:embed words.txt
var words []byte
var Words []string

func init() {
	scanner := bufio.NewScanner(bytes.NewBuffer(words))
	scanner.Split(bufio.ScanLines)
	for scanner.Scan() {
		Words = append(Words, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}
	sort.Strings(Words)
}
