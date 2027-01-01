// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

// p1-modell: fpvOS's SSH login (root/root) of a rebuilt P1 Air Unit, for tools/test_seite_p1airoeff.py.
//
//	p1-modell ADDRESS FOLDER
//
// What the patcher sends runs in the shell of this PC, with R=FOLDER as the unit's files. While FOLDER/aus
// exists the unit is switched off: every connection ends at once. Only for a network of the test's own.
package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"os/exec"

	"golang.org/x/crypto/ssh"
)

func main() {
	if len(os.Args) != 3 {
		log.Fatal("p1-modell ADDRESS FOLDER")
	}
	_, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		log.Fatal(err)
	}
	host, err := ssh.NewSignerFromKey(key)
	if err != nil {
		log.Fatal(err)
	}
	cfg := &ssh.ServerConfig{PasswordCallback: func(c ssh.ConnMetadata, p []byte) (*ssh.Permissions, error) {
		if c.User() == "root" && string(p) == "root" {
			return nil, nil
		}
		return nil, errors.New("wrong login")
	}}
	cfg.AddHostKey(host)
	l, err := net.Listen("tcp4", os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("bereit")
	for {
		c, err := l.Accept()
		if err != nil {
			log.Fatal(err)
		}
		if _, err := os.Stat(os.Args[2] + "/aus"); err == nil {
			c.Close()
			continue
		}
		go serve(c, cfg, os.Args[2])
	}
}

func serve(c net.Conn, cfg *ssh.ServerConfig, root string) {
	defer c.Close()
	_, chans, reqs, err := ssh.NewServerConn(c, cfg)
	if err != nil {
		return
	}
	go ssh.DiscardRequests(reqs)
	for nc := range chans {
		ch, rq, err := nc.Accept()
		if err != nil {
			return
		}
		go func() {
			defer ch.Close()
			for r := range rq {
				if r.Type != "exec" || string(r.Payload[4:]) != "sh" {
					r.Reply(false, nil)
					continue
				}
				r.Reply(true, nil)
				x := exec.Command("sh")
				x.Env = append(os.Environ(), "R="+root)
				x.Stdin, x.Stdout, x.Stderr = ch, ch, ch.Stderr()
				status := []byte{0, 0, 0, 0}
				if x.Run() != nil {
					status[3] = 1
				}
				ch.SendRequest("exit-status", false, status)
				return
			}
		}()
	}
}
