package main

import (
	"encoding/json"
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
	h.Replace("Access-Control-Allow-Origin", "*")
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
	case "OPTIONS":
		w.WriteStatusLine(response.StatusSuccess);
		h.Replace("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PATCH");
		h.Replace("Access-Control-Allow-Headers", "authorization")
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

func handleGET(w *response.Writer, req *request.Request, h *headers.Headers) {
	target, err := url.Parse(req.RequestLine.RequestTarget);
	if err != nil {
		WriteBadRequest(w);
		return;
	}

	switch (target.EscapedPath()) {
		case "/grid":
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
			WriteJSON(world, w, h);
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
			
			SignupPlayer(parts[1]);
			w.WriteStatusLine(response.StatusSuccess);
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
