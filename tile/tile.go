package tile

import (
	"bytes"
	"errors"
	"fmt"
	"sort"
	"strings"
)

type Tile string

type Tiles []Tile

func (ts Tiles) FindIn(words []string) []string {
	prefix := ts.String()
	start, found := sort.Find(len(words), func(i int) int {
		word := words[i]
		if word < prefix {
			return 1
		}
		if strings.HasPrefix(word, prefix) {
			return 0
		}
		return -1
	})
	if !found {
		return nil
	}
	end, _ := sort.Find(len(words)-start, func(i int) int {
		if strings.HasPrefix(words[i+start], prefix) {
			return 1
		}
		return 0
	})
	return words[start : end+start]
}

var next = errors.New(`next`)

func (ts Tiles) eachPermutation(prefix int, words []string) []string {
	if prefix >= len(ts) {
		return nil
	}
	var found []string

	tss := ts[prefix:]
	for i := range tss {
		tss[0], tss[i] = tss[i], tss[0]
		matches := ts[:prefix+1].FindIn(words)
		switch len(matches) {
		case 0:
			// noop
		case 1:
			if matches[0] == ts[:prefix+1].String() {
				found = append(found, matches[0])
			}
		default:
			if matches[0] == ts[:prefix+1].String() {
				found = append(found, matches[0])
			}
			found = append(found, ts.eachPermutation(prefix+1, matches)...)
		}
		tss[0], tss[i] = tss[i], tss[0]
	}
	return found
}

func (ts Tiles) FindAllIn(words []string) []string {
	return ts.eachPermutation(0, words)
}

func (ts Tiles) String() string {
	buff := new(bytes.Buffer)
	for _, t := range ts {
		fmt.Fprint(buff, t)
	}
	return buff.String()
}
