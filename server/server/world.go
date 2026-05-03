package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"psg-backend/common"
	"psg-backend/internal/request"
	"psg-backend/internal/response"
)

type CountryID int;
type TerrainID int;
type BuildingID int;

const (
	TerrainVoid = iota
)

const (
	BuildingNothing = iota
	BuildingCity
)

type Cell struct {
	Owner CountryID;
	Ter TerrainID;
	Building BuildingID;
}

type World struct {
	GridLength int32;
	GridWidth int32;
	Grid [][]Cell;
}

func PatchCell(X int, Y int, w *response.Writer, req *request.Request) error {
	if X < 0 || Y < 0 || X >= int(world.GridLength) || Y >= int(world.GridWidth) {
		log.Printf("client attempted to get cell out of range");
		w.WriteStatusLine(response.StatusNotFound);
		w.WriteHeaders();
		return errors.New("out of range");
	}

	var fields map[string]json.RawMessage;
	cell := &world.Grid[X][Y];
	err := json.Unmarshal(req.Body, &fields);
	for key, raw := range fields {
		switch (key) {
			case "Owner":
				err = json.Unmarshal(raw, &world.Grid[X][Y].Owner);
			case "Building":
				err = json.Unmarshal(raw, &world.Grid[X][Y].Building);
			case "Ter":
				err = json.Unmarshal(raw, &cell.Ter);
		}
		if err != nil {
			log.Printf("error marshaling json: %v", err);
			WriteInternalFailure(w)
			return nil;
		}
	}
	return nil;
}

func initChecks(args []string) {
	regenarateFlag := false;
	if len(args) > 1 {
		regenarateFlag = args[1] == "--regenarate";
	}
	if !common.FileExists(worldf) {
		os.Mkdir(worldf, os.ModePerm)
	}
	if regenarateFlag || !common.FileExists(worldf + "/world.json") {
		log.Println("running world initialization");
		f, err := os.Create(worldf + "/world.json");
		if err != nil {
			log.Printf("error while creating file: %v", err);
		}
		f.Truncate(0);
		gridL := int32(0);
		gridW := int32(0);
		fmt.Print("length of the grid: ");
		fmt.Scan(&gridL);
		fmt.Print("width of the grid: ");
		fmt.Scan(&gridW);

		grid := make([][]Cell, gridL);
		for i := range grid {
			grid[i] = make([]Cell, gridW);
		}
		for i := range gridL {
			for j := range gridW {
				grid[i][j].Owner = -1;
				grid[i][j].Ter = TerrainVoid;
				grid[i][j].Building = BuildingNothing;
			}
		}

		world := World{
			gridL,
			gridW,
			grid,
		}
		encoded, err := json.Marshal(world)
		if err != nil {
			log.Printf("error while encoding into json: %v", err);
		}
		f.WriteAt(encoded, 0);

		f.Close()
	}

	// players
	Players = []Player{};
	if !common.FileExists("./players") {
		os.Mkdir("./players", os.ModePerm);
	}

	if regenarateFlag || !common.FileExists("./players/players.json") {
		f, err := os.Create("./players/players.json")
		if err != nil {
			log.Printf("error while creating file: %v", err);
		}
		f.Truncate(0);
		encoded, err := json.Marshal(Players);
		if err != nil {
			log.Printf("error while encoding into json: %v", err);
		}
		f.WriteAt(encoded, 0);
		f.Close();
	}


	// world
	common.UnmarshalJSON(worldf + "/world.json", &world);

	// players
	common.UnmarshalJSON("./players/players.json", &Players);
}

func ExitChecks() {
	// world.json
	worldJSON, err := os.Create(worldf + "/world.json");
	if err != nil {
		log.Fatalf("error while opening world.json: %v", err);
	}
	encoded, err := json.Marshal(world)
	if err != nil {
		log.Printf("error while encoding into json: %v", err);
	}
	_, err = worldJSON.WriteAt(encoded, 0);
	if err != nil {
		log.Printf("error while encoding into json: %v", err);
	}

	worldJSON.Close();
}
