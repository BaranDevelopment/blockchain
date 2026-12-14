// Генератор общедоступных тестовых ключей. Не включается в образ ноды.
package main

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"blockchain/pkg/client"
)

func main() {
	if err := os.MkdirAll("demo", 0700); err != nil {
		log.Fatal(err)
	}
	for i, name := range []string{"alice", "bob", "charlie", "admin"} {
		path := filepath.Join("demo", name+".wallet")
		f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			log.Fatal(err)
		}
		if _, err = f.Write(bytes.Repeat([]byte{byte(i + 1)}, 32)); err != nil {
			log.Fatal(err)
		}
		if err = f.Close(); err != nil {
			log.Fatal(err)
		}
		w, err := client.LoadWallet(path)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(path, w.Address())
	}
}
