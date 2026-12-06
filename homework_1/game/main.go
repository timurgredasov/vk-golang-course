package main

import (
	"fmt"
	"slices"
	"strings"
)

var world World

func main() {

	initGame()
}

type Room struct {
	RoomName string
	Ways     []string
	Items    map[string]bool
}
type Human struct {
	RoomName string
	Bag      bool
	Items    map[string]bool
}
type World struct {
	Human    *Human
	Rooms    []*Room
	IsOpened bool
}

func NewRoom(roomName string, ways []string, items map[string]bool) *Room {
	return &Room{RoomName: roomName, Ways: ways, Items: items}
}
func NewHuman(roomName string, items map[string]bool) *Human {
	return &Human{RoomName: roomName, Bag: false, Items: items}
}
func initGame() {
	kitchen := NewRoom("кухня", []string{"коридор"}, map[string]bool{})
	hall := NewRoom("коридор", []string{"кухня", "комната", "улица"}, map[string]bool{})
	room := NewRoom("комната", []string{"коридор"}, map[string]bool{"ключи": true, "конспекты": true, "рюкзак": true})
	street := NewRoom("улица", []string{"домой"}, map[string]bool{})
	player := NewHuman("кухня", map[string]bool{})
	world.Human = player
	world.Rooms = []*Room{kitchen, hall, room, street}
	world.IsOpened = false
}
func lookAround() string {
	if world.Human.RoomName == "кухня" {
		if world.Human.Bag {
			return "ты находишься на кухне, на столе: чай, надо идти в универ. можно пройти - коридор"
		}
		return "ты находишься на кухне, на столе: чай, надо собрать рюкзак и идти в универ. можно пройти - коридор"
	} else if world.Human.RoomName == "комната" {
		if world.Human.Bag {
			if world.Human.Items["ключи"] && world.Human.Items["конспекты"] {
				return "пустая комната. можно пройти - коридор"

			} else if world.Human.Items["ключи"] {
				return "на столе: конспекты. можно пройти - коридор"
			} else if world.Human.Items["конспекты"] {
				return "на столе: ключи. можно пройти - коридор"
			}
			return "на столе: ключи, конспекты. можно пройти - коридор"
		}
		return "на столе: ключи, конспекты, на стуле: рюкзак. можно пройти - коридор"
	}

	return "неизвестная команда"
}
func walk(next string) string {
	waysList := []string{}
	for _, room := range world.Rooms {
		if world.Human.RoomName == room.RoomName {
			waysList = room.Ways
		}
	}
	if slices.Contains(waysList, next) {
		if next == "коридор" || next == "домой" {
			world.Human.RoomName = "коридор"
			return "ничего интересного. можно пройти - кухня, комната, улица"
		}
		if next == "комната" {
			world.Human.RoomName = next
			return "ты в своей комнате. можно пройти - коридор"
		}
		if next == "кухня" {
			world.Human.RoomName = next
			return "кухня, ничего интересного. можно пройти - коридор"
		}
		if next == "улица" {
			if !world.Human.Items["ключи"] || !world.IsOpened {
				return "дверь закрыта"
			}
			world.Human.RoomName = next
			return "на улице весна. можно пройти - домой"
		}
	}
	return "нет пути в " + next
}
func wear(param string) string {
	if param == "рюкзак" && world.Human.RoomName == "комната" {
		world.Human.Bag = true
		for _, room := range world.Rooms {
			if room.RoomName == "комната" {
				room.Items["рюкзак"] = false
			}
		}
		return "вы надели: рюкзак"
	}
	return "неизвестная команда"
}
func take(param string) string {
	if !world.Human.Bag {
		return "некуда класть"
	}
	for i, room := range world.Rooms {
		if room.RoomName == world.Human.RoomName && room.Items[param] {
			world.Human.Items[param] = true
			world.Rooms[i].Items[param] = false
			return fmt.Sprintf("предмет добавлен в инвентарь: %s", param)
		}
	}
	return "нет такого"
}
func apply(param, param2 string) string {
	if param == "ключи" && world.Human.Items["ключи"] && world.Human.RoomName == "коридор" {
		if param2 == "дверь" {
			world.IsOpened = true
			return "дверь открыта"
		}
		return "не к чему применить"
	}
	return "нет предмета в инвентаре - " + param
}
func handleCommand(command string) string {
	input := strings.Split(command, " ")
	cmd := input[0]
	param := ""
	param2 := ""
	if len(input) > 1 {
		param = input[1]
	}
	if len(input) > 2 {
		param2 = input[2]
	}
	switch cmd {
	case "осмотреться":
		return lookAround()
	case "идти":

		if param != "" {
			return walk(input[1])
		}
		return "неизвестная команда"
	case "надеть":
		return wear(param)
	case "взять":
		return take(param)
	case "применить":
		return apply(param, param2)
	}
	return "неизвестная команда"
}
