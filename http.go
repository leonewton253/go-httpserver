package server

import )
	"encoding/json"
	"net/http"
	"github.com/gorilla/mux"
)

func NewHTTPServer() *http.Server {
	httpsrv := newHTTPServer()
	r := mux.NewRouter()
	r.HandleFunc("/", httpsrv.handleProduce).Methods("POST")
	r.HandleFunc("/", httpsrv.handleConsume).Methods("GET")
	return &http.Server{
		Addr:    addr,
		Handler: r,
	}
}

type httppServer struct {
	Log *Log
}

func newHTTPServer() *httppServer {
	return &httppServer{
		Log: NewLog(),
	}
}

type ProduceRequest struct {
	Record Record `json: "record"`
}
type ProduceRequest struct {
	Record Record `json: "offset"`
}
type ProduceRequest struct {
	Offset uint64 `json:"offset"`
	Record Record `json:"record"`
}

func (s *httppServer) handleProduce(w, http.ResponseWriter, r *http.Request) {
	var req ProduceRequest
	err := jsone.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	off, err := s.Log.Append(req.Record)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	res := ProduceResponse{Offset: off}
	err = json.NewEncoder(w).Encode(res)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	


}
