package main

import (
	"fmt"
	"os"
	"quartiles/data"
	"quartiles/ui"
	"quartiles/web"
	"sort"

	"github.com/apex/log"
	"github.com/apex/log/handlers/cli"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/pflag"
)

type Subcommand int

const (
	UI Subcommand = iota
	WebServer
)

type Options struct {
	Debug bool
	Subcommand
	Addr     string
	ServeOne bool
	Live     bool
}

func GetOptions() *Options {
	o := new(Options)
	pflag.BoolVarP(&o.Debug, `debug`, `g`, false, `turns on extra verbose logging`)
	pflag.StringVarP(&o.Addr, `address`, `a`, `0.0.0.0:9099`, `if the webserver is started, the address to serve on`)
	pflag.BoolVarP(&o.ServeOne, `one`, `1`, false, `if the webserver is started, serve one request then exit; use for Launch Agents`)
	pflag.BoolVarP(&o.Live, `live`, `l`, false, `serve from the file system instead of the embedded data`)

	pflag.Parse()

	if o.Debug {
		log.SetLevel(log.DebugLevel)
	} else {
		log.SetLevel(log.InfoLevel)
	}

	log.SetHandler(cli.New(os.Stderr))

	if pflag.NArg() > 0 {
		switch pflag.Arg(0) {
		case `serve`, `webserver`, `web`:
			o.Subcommand = WebServer
		default:
			o.Subcommand = UI
		}
	}
	return o
}

func (o *Options) Run() error {
	switch o.Subcommand {
	case UI:
		return o.runUI()
	case WebServer:
		return o.runWebServer()
	default:
		return fmt.Errorf(`unknown subcommand: %d`, o.Subcommand)
	}
}

func (o *Options) runUI() error {
	ui := new(ui.UI)
	if _, err := tea.NewProgram(ui).Run(); err != nil {
		return fmt.Errorf(`could not create new UI program: %w`, err)
	}
	matches := ui.Tiles.FindAllIn(data.Words)
	sort.Sort(matches)

	for _, match := range matches {
		fmt.Println(match)
	}
	return nil
}

func (o *Options) runWebServer() error {
	s := &web.Server{
		ServeOne: o.ServeOne,
		Live:     o.Live,
	}
	return s.Run(o.Addr)
}

func main() {
	if err := GetOptions().Run(); err != nil {
		fmt.Fprintln(os.Stderr, `ERROR: `+err.Error())
		os.Exit(-1)
	}
}
