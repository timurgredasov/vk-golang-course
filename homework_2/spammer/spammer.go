package main

import (
	"fmt"
	"sort"
	"sync"
)

func RunPipeline(cmds ...cmd) {
	channels := make([]chan interface{}, len(cmds)+1)
	for i := range len(channels) {
		channels[i] = make(chan interface{})
	}
	wg := &sync.WaitGroup{}
	for i, command := range cmds {
		wg.Add(1)
		go func() {
			defer wg.Done()
			command(channels[i], channels[i+1])
			close(channels[i+1])
		}()
	}
	close(channels[0])
	wg.Wait()
}

func SelectUsers(in, out chan interface{}) {
	var mu sync.Mutex
	userIDs := make(map[uint64]bool)
	wg := &sync.WaitGroup{}

	for email := range in {
		emailStr := email.(string)
		wg.Add(1)
		go func() {
			defer wg.Done()
			user := GetUser(emailStr)
			mu.Lock()
			_, ok := userIDs[user.ID]
			if !ok {
				userIDs[user.ID] = true
				out <- user
			}
			mu.Unlock()
		}()

	}
	wg.Wait()
}

func SelectMessages(in, out chan interface{}) {
	wg := &sync.WaitGroup{}
	for u := range in {
		wg.Add(1)
		user1 := u.(User)
		u2, ok := <-in
		go func() {
			defer wg.Done()
			if ok {
				user2 := u2.(User)
				msgs, _ := GetMessages(user1, user2)
				for _, msg := range msgs {
					out <- msg
				}
			} else {
				msgs, _ := GetMessages(user1)
				for _, msg := range msgs {
					out <- msg
				}
			}
		}()
	}
	wg.Wait()
}

func CheckSpam(in, out chan interface{}) {
	buffChannel := make(chan struct{}, 5)
	wg := &sync.WaitGroup{}
	for i := range in {
		id := i.(MsgID)
		wg.Add(1)
		go func() {
			defer wg.Done()
			buffChannel <- struct{}{}
			isSpam, err := HasSpam(id)
			if err == nil {
				out <- MsgData{
					ID:      id,
					HasSpam: isSpam,
				}
			}
			_ = <-buffChannel
		}()
	}
	wg.Wait()
}

func CombineResults(in, out chan interface{}) {
	sliceMsgHasSpam := make([]MsgData, 0)
	sliceMsgHasntSpam := make([]MsgData, 0)
	for i := range in {
		mData := i.(MsgData)
		if mData.HasSpam {
			sliceMsgHasSpam = append(sliceMsgHasSpam, mData)
		} else {
			sliceMsgHasntSpam = append(sliceMsgHasntSpam, mData)
		}
	}
	sort.Slice(sliceMsgHasSpam, func(i, j int) bool {
		return sliceMsgHasSpam[i].ID < sliceMsgHasSpam[j].ID
	})
	sort.Slice(sliceMsgHasntSpam, func(i, j int) bool {
		return sliceMsgHasntSpam[i].ID < sliceMsgHasntSpam[j].ID
	})
	for _, m := range sliceMsgHasSpam {
		resStr := fmt.Sprintf("true %d", m.ID)
		out <- resStr
	}
	for _, m := range sliceMsgHasntSpam {
		resStr := fmt.Sprintf("false %d", m.ID)
		out <- resStr
	}
}
