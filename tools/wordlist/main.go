package main

import (
	"bufio"
	"embed"
	"fmt"
	"io/fs"
	"os"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/charmbracelet/log"
	"github.com/spf13/pflag"
)

//go:embed data/*.txt
var data embed.FS
var listLists bool
var debug bool

func main() {
	pflag.BoolVarP(&listLists, `list`, `l`, false, `list available word lists`)
	pflag.BoolVarP(&debug, `debug`, `g`, false, `extra-verbose logging`)
	pflag.Parse()
	if listLists {
		if err := fs.WalkDir(data, `data`, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return fmt.Errorf(`error walking embedded data directory: %w`, err)
			}
			if entry.IsDir() {
				return nil
			}
			if !strings.HasSuffix(path, `.txt`) {
				return nil
			}
			fmt.Println(strings.TrimPrefix(strings.TrimSuffix(path, `.txt`), `data/`))
			return nil
		}); err != nil {
			log.With(`Error`, err).Fatal(`could not list available data files`)
		}
		return
	}
	if debug {
		log.SetLevel(log.DebugLevel)
	} else {
		log.SetLevel(log.InfoLevel)
	}
	log.SetOutput(os.Stderr)
	var list string
	if pflag.NArg() == 0 {
		list = `collins_scrabble`
	} else {
		list = pflag.Arg(0)
	}
	file, err := data.Open(`data/` + list + `.txt`)
	if err != nil {
		log.With(`Error`, err).Fatalf(`could not get data file %s.txt`, list)
	}
	defer file.Close()
	log.With(`list`, list).Debug(`using list`)
	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanLines)

scanner:
	for scanner.Scan() {
		text := scanner.Text()
		logger := log.With(`word`, text)
		if len(text) < 2 {
			logger.Debug(`word is too short`)
			continue scanner
		}
		bdata := []byte(text)
		for i := range bdata[:len(bdata)-1] {
			rdata := bdata[i : i+1]
			if !utf8.FullRune(rdata) {
				logger.With(`rdata`, string(rdata), `@`, i).Debug(`has multibyte rune`)
				continue scanner
			}
			r, _ := utf8.DecodeRune(rdata)
			if !unicode.IsLetter(r) {
				logger.Debug(`has non-letter rune`)
				continue scanner
			}
		}
		fmt.Println(strings.ToLower(text))
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}
}
