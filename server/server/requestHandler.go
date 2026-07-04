package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/url"
	"psg-backend/common"
	"psg-backend/internal/headers"
	"psg-backend/internal/request"
	"psg-backend/internal/response"
	"strconv"
	"strings"
)

func handler(w *response.Writer, req *request.Request) {
	h := w.DefaultHeaders();
	w.AllowOrigin = "*"; // temp

	switch (req.RequestLine.Method) {
	case "GET":
		handleGET(w, req, &h);
		return;
	case "POST":
		handlePOST(w, req, &h);
		return;
	case "PUT":
		handlePUT(w, req, &h);
		return;
	case "PATCH":
		handlePATCH(w, req, &h);
		return;
	case "DELETE":
		handleDELETE(w, req, &h);
		return;
	case "OPTIONS":
		w.WriteStatusLine(response.StatusSuccess);
		h.Replace("Access-Control-Allow-Methods", "POST, PATCH, PUT, GET, OPTIONS, PATCH, DELETE");
		h.Replace("Access-Control-Allow-Headers", "authorization");
		h.Replace("Access-Control-Expose-Headers", "PSG-Game-State");
		h.Replace("PSG-Game-State", string(world.ServerState.InitState));
		w.AssignHeaders(h);
		w.WriteHeaders()
		return;
	}
	w.WriteStatusLine(response.StatusNotImplemented);
	w.WriteHeaders();
}

func WriteInternalFailure(w *response.Writer) {
	w.WriteStatusLine(response.StatusInternalFailure);
	w.WriteHeaders();
}

func WriteBadRequest(w *response.Writer) {
	w.WriteStatusLine(response.StatusBadRequest);
	w.WriteHeaders();
}

func WriteForbidden(w *response.Writer) {
	w.WriteStatusLine(response.StatusForbidden);
	w.WriteHeaders();
}

func Write404(w *response.Writer) {
	w.WriteStatusLine(response.StatusNotFound);
	w.WriteHeaders();
}

func WriteUnauthorized(w *response.Writer, addInfo string) {
	w.WriteStatusLine(response.StatusUnauthorized);
	w.Headers.Set("Access-Control-Expose-Headers", "WWW-Authenticate");
	w.Headers.Replace("WWW-Authenticate", "Basic realm=\""+addInfo+"\"")
	w.WriteHeaders();
}

func GetLengthString(d []byte) string {
	len := strconv.Itoa(len(d));
	return len;
}

func WriteJSON(object any, w *response.Writer, h *headers.Headers) {
	data, err := json.Marshal(object);
	if err != nil {
		log.Printf("error marshaling json: %v", err);
		WriteInternalFailure(w)
		return;
	}
	w.WriteStatusLine(response.StatusSuccess);
	h.Replace("Content-Length", GetLengthString(data))
	h.Replace("Content-Type", "application/json")
	w.AssignHeaders(*h);
	w.WriteHeaders();
	w.WriteBody(data);
}

func WriteCell(X int, Y int, w *response.Writer, h *headers.Headers) {
	if X < 0 || Y < 0 || X >= int(world.GridLength) || Y >= int(world.GridWidth) {
		log.Printf("client attempted to get cell out of range");
		w.WriteStatusLine(response.StatusNotFound);
		w.WriteHeaders();
		return;
	}

	data, err := json.Marshal(world.Grid[X][Y])
	if err != nil {
		log.Printf("error marshaling json: %v", err);
		WriteInternalFailure(w)
		return;
	}
	h.Replace("Content-Length", GetLengthString(data))
	h.Replace("Content-Type", "application/json");
	w.WriteStatusLine(response.StatusSuccess);
	w.AssignHeaders(*h);
	w.WriteHeaders();
	w.WriteBody(data);
}

func getAuthFromRequest(w *response.Writer, req *request.Request) (*Player, string, string, error) {
	if !req.Headers.Has("authorization") {
		WriteBadRequest(w);
		return nil, "", "",errors.New("");
	}
	
	parts := strings.Split(req.Headers.Get("authorization"), " ");
	if len(parts) != 2 {
		WriteBadRequest(w);
		return nil, "", "",errors.New("");
	}
	if parts[0] != "Basic" {
		w.WriteStatusLine(response.StatusNotImplemented);
		w.WriteHeaders();
		return nil, "", "",errors.New("");
	}
	auth := parts[1];
	player, playerJSON, found := LookUpPlayer(auth);
	if !found {
		WriteUnauthorized(w, "Incorrect password or username");
		return nil, "", "",errors.New("");
	}
	return player, playerJSON, player.Auth, nil;
}

func handleGET(w *response.Writer, req *request.Request, h *headers.Headers) {
	target, err := url.Parse(req.RequestLine.RequestTarget);
	if err != nil {
		WriteBadRequest(w);
		return;
	}

	switch (target.EscapedPath()) {
		case "/grid":
			_,_,_,err := getAuthFromRequest(w, req);
			if err != nil {
				return;
			}

			quer := target.Query()

			if quer.Has("length") {
				w.WriteStatusLine(response.StatusSuccess);
				w.WriteHeaders();
				w.WriteBody([]byte(strconv.Itoa(int(world.GridLength))));
				return;
			}
			if quer.Has("width") {
				w.WriteStatusLine(response.StatusSuccess);
				w.WriteHeaders();
				w.WriteBody([]byte(strconv.Itoa(int(world.GridWidth))));
				return;
			}

			if !quer.Has("X") || !quer.Has("Y") {
				WriteJSON(world.Grid, w, h);
				return;
			}
			X := common.StoI(quer.Get("X"));
			Y := common.StoI(quer.Get("Y"));
			WriteCell(X, Y, w, h);
			return;

		case "/world":
			_,_,_,err := getAuthFromRequest(w, req);
			if err != nil {
				return;
			}

			WriteJSON(world, w, h);
			return;

		case "/sessions":

			// you have to be logged onto A account to see who are playing
			_,_,_,err := getAuthFromRequest(w, req);
			if err != nil {
				return;
			}
			
			json := ActivePlayersJSON();

			w.WriteStatusLine(response.StatusSuccess);
			w.WriteHeaders();
			w.WriteBody(json);
			return;
			
		default:
			Write404(w);
			return;
	}
}

func handlePOST(w *response.Writer, req *request.Request, h *headers.Headers) {
	target, err := url.Parse(req.RequestLine.RequestTarget);
	if err != nil {
		WriteBadRequest(w);
		return;
	}

	switch (target.EscapedPath()) {
		case "/grid":
			_,_,_,err := getAuthFromRequest(w, req);
			if err != nil {
				return;
			}

			quer := target.Query()

			if quer.Has("length") {
				WriteForbidden(w);
				return;
			}
			if quer.Has("width") {
				WriteForbidden(w);
				return;
			}

			if !quer.Has("X") || !quer.Has("Y") {
				WriteForbidden(w);
				return;
			}
			//X := common.StoI(quer.Get("X"));
			//Y := common.StoI(quer.Get("Y"));
			//PatchCell(X, Y, w, req)
			//w.WriteStatusLine(response.StatusSuccess);
			//h.Replace("Content-Location", "/grid");
			//w.WriteHeaders();
			// TODO: implement
			w.WriteStatusLine(response.StatusNotImplemented);
			w.WriteHeaders();
			return;

		case "/world":
			WriteForbidden(w);
			return;

		case "/session":
			player, playerJSON, _, err := getAuthFromRequest(w, req);
			if err != nil {
				return; // things should have been already handeled
			}
			StartSession(*player);

			w.WriteStatusLine(response.StatusSuccess);
			w.AssignHeaders(*h);
			w.WriteHeaders();
			w.WriteBody([]byte(playerJSON));
			return;

		case "/players":
			if !req.Headers.Has("authorization") {
				WriteBadRequest(w);
				return;
			}
			
			parts := strings.Split(req.Headers.Get("authorization"), " ");
			if len(parts) != 2 {
				WriteBadRequest(w);
				return;
			}
			if parts[0] != "Basic" {
				w.WriteStatusLine(response.StatusNotImplemented);
				w.WriteHeaders();
				return;
			}

			auth := parts[1];
			name, err := common.AuthParseName(auth);
			if err != nil {
				WriteInternalFailure(w);
				return;
			}
			if name == "" {
				WriteUnauthorized(w, "Username is empty");
				return;
			}

			_, found := LookUpPlayerByUser(name);
			if found {
				WriteUnauthorized(w, "Username is already taken");
				return;
			}
			
			
			err = SignupPlayer(auth);
			if err != nil {
				WriteInternalFailure(w);
				return;
			}
			w.WriteStatusLine(response.StatusCreated);
			w.AssignHeaders(*h);
			w.WriteHeaders();
			log.Printf("Signed up: %v", parts[1]);

		default:
			Write404(w);
			return;
	}
}

func handlePUT(w *response.Writer, req *request.Request, h *headers.Headers) {
	// TODO: сделать
}

func handlePATCH(w *response.Writer, req *request.Request, h *headers.Headers) {
	target, err := url.Parse(req.RequestLine.RequestTarget);
	if err != nil {
		WriteBadRequest(w);
		return;
	}

	switch (target.EscapedPath()) {
		case "/grid":
			quer := target.Query()

			if quer.Has("length") {
				WriteForbidden(w);
				return;
			}
			if quer.Has("width") {
				WriteForbidden(w);
				return;
			}

			if !quer.Has("X") || !quer.Has("Y") {
				WriteForbidden(w);
				return;
			}
			X := common.StoI(quer.Get("X"));
			Y := common.StoI(quer.Get("Y"));
			err := PatchCell(X, Y, w, req)
			if err != nil {return;}
			w.WriteStatusLine(response.StatusSuccess);
			h.Replace("Content-Location", "/grid");
			w.WriteHeaders();
			return;

		case "/world":
			WriteForbidden(w);
			return;

		default:
			Write404(w);
			return;
	}
}

func handleDELETE(w *response.Writer, req *request.Request, h *headers.Headers) {
	target, err := url.Parse(req.RequestLine.RequestTarget);
	if err != nil {
		WriteBadRequest(w);
		return;
	}

	switch (target.EscapedPath()) {
	case "/session":
		player, _, _, err := getAuthFromRequest(w, req);
		if err != nil {
			return;
		}
		err = DeleteSession(*player);
		if err != nil {
			WriteUnauthorized(w, "Incorrect password or username");
			return;
		}
		w.WriteStatusLine(response.StatusSuccess);
		w.WriteHeaders();
		return;

	default:
		Write404(w);
		return;
	}
}
