package main

import (
	"encoding/json"
	"net/http"
	"strings"
)

// The Contract Validation Server is a small shop API with no OpenAPI spec. The same routes are
// served twice: under /before as a consumer built against it, and under /after as a later release
// that changed it. contract_workspace holds the scenarios that say what is relied on; the changes
// are listed in docs/enhancements/2026-11-30-contract-validation-server.md.
const contractToken = "shop-token"

// contractPassword shares no part with a name in the sample: a secret is masked wherever its text
// appears, and the password "shop" turned shopToken into ***Token.
const contractPassword = "demo-pass-7291"

func newContractMux() http.Handler {
	mux := http.NewServeMux()
	for _, release := range []string{"before", "after"} {
		changed := release == "after"
		route := func(pattern string, h func(w http.ResponseWriter, r *http.Request, changed bool)) {
			method, path, _ := strings.Cut(pattern, " ")
			mux.HandleFunc(method+" /"+release+path, func(w http.ResponseWriter, r *http.Request) { h(w, r, changed) })
		}
		route("GET /health", contractHealth)
		route("POST /token", contractSignIn)
		route("GET /account", contractAccount)
		route("GET /customers/{id}", contractCustomer)
		route("GET /orders/{id}", contractOrder)
		route("POST /orders", contractCreateOrder)
		route("GET /products", contractProducts)
	}
	return localOnlyMiddleware(mux)
}

func contractHealth(w http.ResponseWriter, _ *http.Request, _ bool) {
	demoWriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// contractSignIn renames the token field in the later release.
func contractSignIn(w http.ResponseWriter, r *http.Request, changed bool) {
	var in struct{ Username, Password string }
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.Username != "shop" || in.Password != contractPassword {
		demoErrJSON(w, http.StatusUnauthorized, "wrong user name or password")
		return
	}
	field := "access_token"
	if changed {
		field = "token"
	}
	demoWriteJSON(w, http.StatusOK, map[string]string{field: contractToken})
}

func contractAccount(w http.ResponseWriter, r *http.Request, _ bool) {
	if r.Header.Get("Authorization") != "Bearer "+contractToken {
		demoErrJSON(w, http.StatusUnauthorized, "sign in first")
		return
	}
	demoWriteJSON(w, http.StatusOK, map[string]any{"owner": "shop", "plan": "standard"})
}

// contractCustomer renames email, and the field of its error body, in the later release.
func contractCustomer(w http.ResponseWriter, r *http.Request, changed bool) {
	if r.PathValue("id") != "42" {
		field := "error"
		if changed {
			field = "message"
		}
		demoWriteJSON(w, http.StatusNotFound, map[string]string{field: "customer not found"})
		return
	}
	email := "email"
	if changed {
		email = "emailAddress"
	}
	demoWriteJSON(w, http.StatusOK, map[string]any{"id": 42, "name": "Ada Okafor", email: "ada@example.com"})
}

// contractOrder sends total as text and the status in capitals in the later release.
func contractOrder(w http.ResponseWriter, r *http.Request, changed bool) {
	if r.PathValue("id") != "1001" {
		demoErrJSON(w, http.StatusNotFound, "order not found")
		return
	}
	var total any = 59.9
	status := "shipped"
	if changed {
		total, status = "59.90", "SHIPPED"
	}
	demoWriteJSON(w, http.StatusOK, map[string]any{"id": 1001, "customerId": 42, "total": total, "status": status})
}

// contractCreateOrder stores nothing, so that every run starts from the same state. The later
// release answers 200 instead of 201.
func contractCreateOrder(w http.ResponseWriter, r *http.Request, changed bool) {
	var in struct {
		CustomerID int `json:"customerId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.CustomerID == 0 {
		demoErrJSON(w, http.StatusBadRequest, "customerId is required")
		return
	}
	code := http.StatusCreated
	if changed {
		code = http.StatusOK
	}
	demoWriteJSON(w, code, map[string]any{"id": 1002, "customerId": in.CustomerID, "status": "received"})
}

// contractProducts gains a field in the later release, which harms nobody, and changes the
// currency, which would, and which no sample scenario asserts.
func contractProducts(w http.ResponseWriter, _ *http.Request, changed bool) {
	product := map[string]any{"sku": "KB-1", "name": "Keyboard", "price": 49.9, "currency": "EUR"}
	if changed {
		product["rating"], product["currency"] = 4.6, "USD"
	}
	demoWriteJSON(w, http.StatusOK, []map[string]any{product})
}
