package main

import "net/http"

// sanctumRoutes: /lane/go/protected?ability=X, the same contract as the Rust and PHP lanes' /protected so the
// unified Sanctum page can call one shape in every lane: 401 without a token, 403 when the token lacks X, 200 otherwise.
func (r *round2) sanctumRoutes(mux *http.ServeMux) {
	mux.Handle("GET /lane/go/protected", r.h.Sanctum()(http.HandlerFunc(r.protected)))
}

func (r *round2) protected(w http.ResponseWriter, req *http.Request) {
	need := req.URL.Query().Get("ability")
	if need == "" {
		need = "read"
	}
	t := r.h.Ctx(req).Token()
	who := map[string]any{"auth": "token", "user_id": t.TokenableID, "token": t.Name, "token_id": t.ID, "abilities": t.Abilities}
	if !t.Can(need) {
		writeJSON(w, 403, map[string]any{"lane": "go", "error": "token lacks ability", "need": need, "who": who})
		return
	}
	writeJSON(w, 200, map[string]any{"lane": "go", "ok": true, "need": need, "who": who})
}
