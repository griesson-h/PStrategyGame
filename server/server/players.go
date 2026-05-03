package main

import (
	"encoding/json"
	"log"
	"os"
	"psg-backend/common"
)

type Player struct {
	ID       string;
	Auth     string;
}

var Players []Player

func SignupPlayer(auth string) {
	ID := common.ConvertNumberToAlphabetThingy(len(Players)) + common.RandIntString(20);

	newP := Player{
		ID: ID,
		Auth: auth,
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
		log.Printf("error while turnicated file: %v", err);
	}
	_, err = f.WriteAt(encoded, 0);
	if err != nil {
		log.Printf("error while writing to a file: %v", err);
	}
}
