package console

import "net/http"

func (cs *Console) StaticHandler() http.Handler {
	return http.FileServer(http.Dir(cs.webRoot))
}
