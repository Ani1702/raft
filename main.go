//	TODO: Understand how panic changes the flow of the program (in case of a goroutine)
//*	Answer: In case a goroutine panics, the entire application crashes immediately.
//*			It doesn't just kill the one goroutine
//*	Except: If recover() is used inside that goroutine

package main

import (
	"context"
	"flag"
	"fmt"
	"github.com/DNahar74/raft/node"
	"github.com/DNahar74/raft/proto"
	"github.com/DNahar74/raft/utils"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

func main() {
	//	Parse flags
	//	Example: ./raft --id=1 --port=8001 --peers=8002,8003

	// Flag variables return pointers not the actual value
	id := flag.Int("id", 0, "ID of node")
	port := flag.Int("port", 0, "Port of node")
	peersInput := flag.String("peers", "", "Comma separated list of peers")
	flag.Parse()

	if *id == 0 || *port == 0 {
		log.Fatal("ID and port are required")
	}

	// Parsing ',' sep peers
	peerPortsStr := strings.Split(*peersInput, ",")
	peerPorts, err := utils.ConvertToIntArray(peerPortsStr)
	if err != nil {
		peerPorts = []int{}
	}

	fmt.Printf("[Node %d] Starting Raft node on localhost:%d\n", *id, *port)
	fmt.Printf("[Node %d] Known Peers: %v\n", *id, peerPorts)

	//	Graceful shutdown
	shutdownChan := make(chan os.Signal, 1)
	signal.Notify(shutdownChan, os.Interrupt, syscall.SIGTERM)

	//	Run a goroutine to call the node starting
	go func() {
		raftNode := node.Create(fmt.Sprintf(":%d", *port), *id, utils.ConvertToPorts(peerPortsStr))

		if err := raftNode.Start(); err != nil {
			log.Fatalf("[Node %d] Error starting the node", *id)
			//?	Is it required for the goroutine to send a response over the shutdown channel after fatal
			//? No, it calls os.Exit(1) anyways
		}
	}()

	// --- TEMPORARY CONNECTIVITY CHECK ---
	// If I am Node 1, I will try to ping Node 2 after 5 seconds
	if *id == 1 {
		go func() {
			// Give the servers time to start
			time.Sleep(5 * time.Second)

			tgt := peerPorts[0]
			target := fmt.Sprintf(":%d", tgt)
			fmt.Printf("[Node 1] Dialing %s...\n", target)

			client, err := node.Connect(target)
			if err != nil {
				log.Printf("[Node 1] Failed to connect: %v\n", err)
				return
			}

			defer func(client *node.Client) {
				err := client.Close()
				if err != nil {
					log.Printf("[Node 1] Failed to disconnect: %v\n", err)
				}
			}(client)

			// Send a dummy RequestVote
			fmt.Printf("[Node 1] Sending RequestVote to %s...\n", target)
			resp, err := client.SendRequestVote(context.Background(), &proto.RequestVoteRequest{
				Term:        1,
				CandidateId: int32(*id),
			})

			if err != nil {
				log.Printf("[Node 1] RPC Error: %v\n", err)
			} else {
				fmt.Printf("[Node 1] SUCCESS! Response: Term=%d, VoteGranted=%v\n", resp.Term, resp.VoteGranted)
			}
		}()
	}
	// ------------------------------------

	<-shutdownChan
	fmt.Printf("[Node %d] Shutting down the node on localhost:%d\n", *id, *port)
	fmt.Printf("[Node %d] Peers Effected: %v\n", *id, peerPorts)
	//	Blocking Select
	//select {}
}
