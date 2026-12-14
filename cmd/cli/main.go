package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"

	"blockchain/pkg/client"
)

func main() {
	log.SetFlags(0)
	if len(os.Args) < 2 {
		log.Fatal("cli new|address|player|tip|send|grant [flags]")
	}
	cmd := os.Args[1]
	api := flag.String("api", "http://127.0.0.1:8080", "node URL")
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
