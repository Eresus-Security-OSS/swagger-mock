package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"

	"github.com/eresus-security-oss/swagger-mock/internal/config"
	"github.com/eresus-security-oss/swagger-mock/internal/server"
	"github.com/eresus-security-oss/swagger-mock/internal/skill"
)

const serveUsage = "swagger-mock serve [options] <file-path>"
const installSkillUsage = "swagger-mock install-skill"

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}

	switch os.Args[1] {
	case "install-skill":
		if err := installSkill(os.Args[2:]); err != nil && err != flag.ErrHelp {
			log.Fatal(err)
		}
	case "serve":
		if err := serve(os.Args[2:]); err != nil && err != flag.ErrHelp {
			log.Fatal(err)
		}
	default:
		usage()
		os.Exit(2)
	}
}

func serve(args []string) error {
	flags := flag.NewFlagSet("serve", flag.ContinueOnError)
	host := flags.String("host", "127.0.0.1", "HTTP listen host")
	port := flags.Int("port", 8080, "HTTP listen port")
	address := flags.String("addr", "", "HTTP listen address (alternative to --host and --port)")
	flags.Usage = func() {
		fmt.Fprintln(flags.Output(), "Usage:", serveUsage)
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 1 {
		return fmt.Errorf("expected exactly one config file path; usage: %s", serveUsage)
	}
	var addrSet, hostOrPortSet bool
	flags.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "addr":
			addrSet = true
		case "host", "port":
			hostOrPortSet = true
		}
	})
	if addrSet && hostOrPortSet {
		return fmt.Errorf("--addr cannot be combined with --host or --port")
	}
	listenAddr := *address
	if !addrSet {
		listenAddr = net.JoinHostPort(*host, strconv.Itoa(*port))
	}
	cfg, err := config.Load(flags.Arg(0))
	if err != nil {
		return err
	}
	return http.ListenAndServe(listenAddr, server.New(cfg))
}

func installSkill(args []string) error {
	flags := flag.NewFlagSet("install-skill", flag.ContinueOnError)
	flags.Usage = func() {
		fmt.Fprintln(flags.Output(), "Usage:", installSkillUsage)
		fmt.Fprintln(flags.Output(), "Install the agent skill in the current project.")
	}
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("install-skill does not take positional arguments; usage: %s", installSkillUsage)
	}
	path, err := skill.Install(".")
	if err != nil {
		return err
	}
	fmt.Println("Skill available at", path)
	return nil
}

func usage() {
	fmt.Fprintln(os.Stderr, "Usage:", serveUsage)
	fmt.Fprintln(os.Stderr, "      ", installSkillUsage)
	fmt.Fprintln(os.Stderr, "  serve          Serve responses from the specified mock config")
	fmt.Fprintln(os.Stderr, "  install-skill  Install the agent skill in the current project")
}
