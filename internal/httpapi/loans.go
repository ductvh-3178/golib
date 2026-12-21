package httpapi

import "net/http"

type newLoanJSON struct {
	BookID int `json:"book_id"`
}

// createLoan lends a book to the member whose API key came with the request.
func (a *API) createLoan(w http.ResponseWriter, r *http.Request) {
	memberID, ok := MemberID(r.Context())
	if !ok {
		unauthorized(w)
		return
	}
	var in newLoanJSON
	if err := decodeJSON(w, r, &in); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if in.BookID < 1 {
		writeError(w, http.StatusBadRequest, "book_id must be a positive integer")
		return
	}
	loan, err := a.store.Borrow(r.Context(), in.BookID, memberID)
	if err != nil {
		a.writeStoreError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, loan)
}
