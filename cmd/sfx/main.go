// Command sfx writes every sound effect to a WAV file so they can be listened to, and tuned, outside the game.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/sabre-internal/personal.sebastian-luczak1-ctr/sta/internal/sfx"
)

func main() {
	out := flag.String("out", "sfx-out", "directory to write the WAV files to")
	flag.Parse()
	if err := os.MkdirAll(*out, 0o755); err != nil {
		log.Fatal(err)
	}
	bank := sfx.NewBank()
	for id := sfx.ID(0); id < sfx.Count; id++ {
		for variant := range bank.Variants(id) {
			if err := write(filepath.Join(*out, bank.Sound(id, variant).Name+".wav"), bank.Sound(id, variant)); err != nil {
				log.Fatal(err)
			}
		}
	}
	fmt.Println("wrote the sounds to", *out)
}

func write(path string, sound *sfx.Sound) (err error) {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := f.Close(); err == nil {
			err = closeErr
		}
	}()
	return sfx.WriteWAV(f, sound.Data)
}
