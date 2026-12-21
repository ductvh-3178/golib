package httpapi

import "net/http"

type newLoanJSON struct {
	BookID   int `json:"book_id"`
	MemberID int `json:"member_id"`
}

func (a *API) createLoan(w http.ResponseWriter, r *http.Request) {
	var in newLoanJSON
	if err := decodeJSON(w, r, &in); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if in.BookID < 1 || in.MemberID < 1 {
		writeError(w, http.StatusBadRequest, "book_id and member_id must be positive integers")
		return
	}
	loan, err := a.store.Borrow(r.Context(), in.BookID, in.MemberID)
	if err != nil {
		a.writeStoreError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, loan)
}
