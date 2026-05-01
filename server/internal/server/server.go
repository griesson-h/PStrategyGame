package server

import (
	"errors"
	"log"
	"net"
	"psg-backend/common"
	"psg-backend/internal/request"
	"psg-backend/internal/response"
	"strconv"
	"sync/atomic"
)

type Server struct {
	port int
	listener net.Listener
	closed *atomic.Bool
	handler Handler
}

type HandlerError struct {
	Status response.StatusCode
	Message string
}
type Handler func (*response.Writer, *request.Request)

func Serve(port int, handler Handler) (*Server, error) {
	listener, err := net.Listen("tcp", ":" + strconv.Itoa(port));
	if err != nil {
		return nil, err;
	}
	server := &Server{
		port: port,
		listener: listener,
		closed: func () *atomic.Bool {
			bool := atomic.Bool{};
			bool.Store(false);
			return &bool}(),
		handler: handler,
	};

	go server.listen();

	return server, nil;
}

func (s* Server) listen() {
	for (!s.closed.Load()) {
		conn, err := s.listener.Accept();
		if err != nil {
			if s.closed.Load() {
				break;
			}
			log.Printf("unable to listen into connection: %v", err);
			continue; // idk we'll see
		}
		go s.handle(conn);
	}
}


func writeBadRequest(w *response.Writer) {
	w.WriteStatusLine(response.StatusBadRequest);
}

func writeUnsupportedHTTP(w *response.Writer) {
	w.WriteStatusLine(response.StatusHTTPVersionNotSupported);
}

//func writeInternalFailure(w net.Conn, herr *HandlerError) {
//	response.WriteStatusLine(w, herr.Status);
//	h := response.DefaultHeaders(len(herr.Message))
//	response.WriteHeaders(w, h);
//	common.WriteBuf(w, []byte(herr.Message));
//}

func (s* Server) handle(con net.Conn) {
	responseBuff := response.NewWriter();

	defer func() {
		err := con.Close();
		if err != nil {
			log.Printf("error while closing a connection: %v", err);
		}
	}()

	req, err := request.RequestFromReader(con);
	if err != nil {
		writer := response.NewWriter();
		if errors.Is(err, request.NOT_SUPPORTED_HTTP_VERSION) {
			writeUnsupportedHTTP(writer);
		} else {
			writeBadRequest(writer);
		}
		common.WriteBuf(con, writer.Buffer.Bytes());
		return;
	}

	s.handler(responseBuff, req);

	_, err = con.Write(responseBuff.Buffer.Bytes());
	if err != nil {
		log.Printf("error while writing into connection: %v", err);
	}
}

func (s* Server) Close() error {
	s.closed.Store(true);
	err := s.listener.Close();
	if err != nil {
		return err;
	}
	return nil;
}
