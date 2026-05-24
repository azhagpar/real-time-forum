package wsserver

import "net/http"

type wsSrv struct {
	mux *http.ServeMux
	srv *http.Server
}

type WSServer interface {
	Start() error
}

func NewWsServer(addr string) WSServer {
	m := http.NewServeMux()
	return &wsSrv{
		mux: m,
		srv: &http.Server{
			Addr:    addr,
			Handler: m,
		},
	}
}

func (ws *wsSrv) Start() error {
	ws.mux.HandleFunc("/test", ws.testHandler)
	return ws.srv.ListenAndServe()
}

func (ws *wsSrv) testHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Test is successful"))
}
