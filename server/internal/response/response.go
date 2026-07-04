package response

import (
	"bytes"
	"fmt"
	"log"
	"psg-backend/common"
	"psg-backend/internal/headers"
	"strconv"
)

type StatusCode int;
const (
	StatusSuccess = 200
	StatusCreated = 201

	StatusBadRequest = 400
	StatusUnauthorized = 401
	StatusNotFound = 404
	StatusForbidden = 403
	StatusMethodNotAllowed = 405
	StatusConflict = 409
	StatusImATeapot = 418
	StatusUnavailableForLegalReasons = 451
	
	StatusInternalFailure = 500
	StatusNotImplemented = 501
	StatusServiceUnavailable = 503
	StatusHTTPVersionNotSupported = 505
)

var statusReasonPhraseMap = map[StatusCode]string{
	StatusSuccess: "OK",
	StatusCreated: "Created",

	StatusBadRequest: "Bad Request",
	StatusUnauthorized: "Unauthorized",
	StatusNotFound: "Not Found",
	StatusForbidden: "Forbidden",
	StatusMethodNotAllowed: "Method Not Allowed",
	StatusConflict: "Conflict",
	StatusImATeapot: "I'm a teapot",
	StatusUnavailableForLegalReasons: "Unavailable For Legal Reasons",

	StatusInternalFailure: "Internal Server Error",
	StatusNotImplemented: "Not Implemented",
	StatusServiceUnavailable: "Service Unavailable",
	StatusHTTPVersionNotSupported: "HTTP Version Not Supported",
}

type WriterStatus int;

const (
	WriterStatusInit = iota
	WriterStatusStatusLine
	WriterStatusHeaders
	WriterStatusBody
)

type Writer struct {
	Buffer *bytes.Buffer
	Headers headers.Headers
	AllowOrigin string
	status WriterStatus
}

func NewWriter() (*Writer) {
	return &Writer{
		Headers: headers.NewHeaders(),
		Buffer: bytes.NewBuffer([]byte("")),
	}
}

func (w *Writer) WriteStatusLine(status StatusCode) {
	if w.status != WriterStatusInit {
		log.Printf("attempted to write status line out of order")
	}
	w.status = WriterStatusStatusLine;
	common.WriteBuf(w.Buffer, []byte("HTTP/1.1 " + strconv.Itoa(int(status)) + " " + statusReasonPhraseMap[status] + "\r\n"));
}

func (w *Writer) WriteBody(b []byte) {
	if w.status != WriterStatusHeaders {
		log.Printf("attempted to write body out of order")
	}
	w.status = WriterStatusBody;
	w.Headers.Replace("Content-Length", strconv.Itoa(len(b)));
	common.WriteBuf(w.Buffer, []byte(string(b) + "\r\n"));
}

func (w *Writer) StartChunkedBody() {
	if w.status != WriterStatusHeaders {
		log.Printf("attempted to write body out of order")
	}
	w.status = WriterStatusBody;

	w.Headers.Replace("Transfer-Encoding", "chunked")
}

func (w *Writer) WriteChunkedBody(b []byte) {
	common.WriteBuf(w.Buffer, []byte(strconv.FormatInt(int64(len(b)), 16) + "\r\n"));
	common.WriteBuf(w.Buffer, []byte(string(b) + "\r\n"));
}

func (w *Writer) EndChunkedBody(tr *headers.Headers) {
	common.WriteBuf(w.Buffer, []byte("0\r\n"))
	if tr == nil {
		common.WriteBuf(w.Buffer, []byte("\r\n"))
		return;
	}
	trailer := make([]byte, 0);
	for key, value := range *tr {
		trailer = fmt.Appendf(trailer, "%s: %s\r\n", key, value);
	}
	common.WriteBuf(w.Buffer, trailer);
}

func (w *Writer) DefaultHeaders() (headers.Headers) {
	h := headers.NewHeaders();
	h.Replace("Connection", "keep-alive");
	h.Replace("Content-Type", "text/plain");
	return h;
}

func (w *Writer) AssignHeaders(h headers.Headers) {
	w.Headers = h;
}

func (w *Writer) WriteHeaders() {
	if w.status != WriterStatusStatusLine {
		log.Printf("attempted to write headers out of order")
	}
	w.Headers.Replace("Access-Control-Allow-Origin", w.AllowOrigin);
	w.status = WriterStatusHeaders;
	for key, value := range w.Headers {
		common.WriteBuf(w.Buffer, []byte(key + ": " + value + "\r\n"));
	}
	common.WriteBuf(w.Buffer, []byte("\r\n"));
}
