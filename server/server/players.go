package main

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"log"
	"os"
	"psg-backend/common"
	"strings"
)

type Player struct {
	ID       string;
	Auth     string;
	Name     string;
}

var (
	ErrNotFound = errors.New("not found");
)

var Players []Player
var ActiveSessions map[Player]bool

//
func SignupPlayer(auth string) error {
	ID := common.ConvertNumberToAlphabetThingy(len(Players)) + common.RandIntString(20);
	decoded, err := base64.StdEncoding.DecodeString(auth);
	if err != nil {
		log.Printf("error while decoding base64: %v", err);
		return errors.New("base64 decoding failed");
	}

	newP := Player{
		ID: ID,
		Auth: auth,
		Name: strings.Split(string(decoded), ":")[0],
	}
	Players = append(Players, newP);

	f, err := os.Create("./players/players.json");
	if err != nil {
		log.Printf("error while opening/creating a file: %v", err);
	}

	encoded, err := json.Marshal(Players);
	if err != nil {
		log.Printf("error while encoding into json: %v", err);
	}
	err = f.Truncate(0);
	if err != nil {
		log.Printf("error while turnicating file: %v", err);
	}
	_, err = f.WriteAt(encoded, 0);
	if err != nil {
		log.Printf("error while writing to a file: %v", err);
	}
	return nil;
}

func StartSession(player Player) {
	ActiveSessions[player] = true;
	log.Println("Started session with authentification:", player.Auth);
}

func DeleteSession(player Player) error {
	found, _ := ActiveSessions[player];
	if !found {return ErrNotFound;}
	ActiveSessions[player] = false;
	log.Println("Ended session with authentification:", player.Auth);
	return nil;
}

func LookUpPlayer(auth string) (*Player, string, bool) {
	for _, player := range Players {
		if player.Auth == auth {
			encoded, err := json.Marshal(player);
			if err != nil {
				log.Printf("error while marsheling into json: %v", err);
			}
			return &player, string(encoded), true;
		}
	}
	return nil, "", false;
}

func LookUpPlayerByID(id string) (string, bool) {
	for _, player := range Players {
		if player.ID == id {
			encoded, err := json.Marshal(player);
			if err != nil {
				log.Printf("error while marsheling into json: %v", err);
			}
			return string(encoded), true;
		}
	}
	return "", false;
}

func LookUpPlayerByUser(name string) (string, bool) {
	for _, player := range Players {
		if player.Name == name {
			encoded, err := json.Marshal(player);
			if err != nil {
				log.Printf("error while marsheling into json: %v", err);
			}
			return string(encoded), true;
		}
	}
	return "", false;
}

func ActivePlayersJSON() []byte {
	list := make([]Player, 0);
	for player, online := range ActiveSessions {
		if !online {continue;}
		list = append(list, player);
	}
	for i := range list {
		list[i].Auth = "idi naher";
	}
	encoded, _ := json.Marshal(list)
	return encoded;
}
