package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"blockchain/pkg/client"
)

func main() {
	log.SetFlags(0)
	args := os.Args[1:]
	if len(args) == 0 || strings.HasPrefix(args[0], "-") || args[0] == "shell" {
		if len(args) > 0 && args[0] == "shell" {
			args = args[1:]
		}
		api := flag.String("api", defaultAPI, "HTTP-адрес ноды")
		file := flag.String("wallet", "", "кошелёк игрока (по умолчанию — выбор из списка)")
		flag.CommandLine.Parse(args)
		if flag.NArg() != 0 {
			log.Fatal("лишний аргумент: ", flag.Arg(0))
		}
		if err := runShell(*file, *api, os.Stdin, os.Stdout); err != nil {
			log.Fatal(err)
		}
		return
	}
	cmd := args[0]
	api := flag.String("api", defaultAPI, "node URL")
	file := flag.String("wallet", "player.wallet", "wallet file")
	to := flag.String("to", "", "recipient or player address")
	item := flag.String("item", "", "item ID")
	amount := flag.Uint64("amount", 0, "coins")
	flag.CommandLine.Parse(os.Args[2:])
	if flag.NArg() != 0 {
		log.Fatal("unexpected argument: ", flag.Arg(0))
	}
	c := client.New(*api)
	switch cmd {
	case "new":
		w, err := client.NewWallet()
		if err != nil {
			log.Fatal(err)
		}
		if err := w.Save(*file); err != nil {
			log.Fatal(err)
		}
		fmt.Println(w.Address())
	case "tip":
		printResult(c.Tip())
	case "player":
		printResult(c.Player(*to))
	case "address", "grant", "send":
		w, err := client.LoadWallet(*file)
		if err != nil {
			log.Fatal(err)
		}
		switch cmd {
		case "address":
			fmt.Println(w.Address())
		case "grant":
			printResult(c.Grant(w, *to))
		case "send":
			printResult(c.Transfer(w, *to, *item, *amount))
		}
	default:
		log.Fatal("unknown command: ", cmd)
	}
}

func printResult(value any, err error) {
	if err != nil {
		log.Fatal(err)
	}
	out := json.NewEncoder(os.Stdout)
	out.SetIndent("", "  ")
	if err := out.Encode(value); err != nil {
		log.Fatal(err)
	}
}
