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
		writeRequestError(w, err)
		return
	}
	if in.BookID < 1 {
		writeFieldErrors(w, map[string]string{"book_id": "phải là số nguyên dương"})
		return
	}
	loan, err := a.store.Borrow(r.Context(), in.BookID, memberID, a.now())
	if err != nil {
		a.writeStoreError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, toLoanJSON(loan))
}
