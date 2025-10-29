package main

import (
	"fmt"
	"log"
	"sync"
	"time"
)

type Message struct {
	chats   []string
	friends []string
}

func main() {
	now := time.Now()
	id := getUserByName("john")
	println(id)

	wg := &sync.WaitGroup{}      // instance waiting group for goroutines to finish
	ch := make(chan *Message, 2) // buffered channel with 2 slots

	wg.Add(2) // 2 goroutines

	go getUserChats(id, ch, wg)
	go getUserFriends(id, ch, wg)

	wg.Wait() // wait for all goroutines to finish

	close(ch) // close channel to avoid deadlock after all goroutines are done

	for msg := range ch {
		log.Println(msg)
	}

	log.Println(time.Since(now))
}

func getUserFriends(id string, ch chan<- *Message, wg *sync.WaitGroup) {
	time.Sleep(time.Second * 1)

	ch <- &Message{
		friends: []string{"john", "jane", "joe", "jame", "tiago"},
	}

	wg.Done() // trigger done for this process
}

func getUserChats(id string, ch chan<- *Message, wg *sync.WaitGroup) {
	time.Sleep(time.Second * 2)

	ch <- &Message{
		chats: []string{"john", "jane", "joe"},
	}

	wg.Done() // trigger done for this process
}

func getUserByName(name string) string {
	time.Sleep(time.Second * 1)

	return fmt.Sprintf("%s-2", name)
}
