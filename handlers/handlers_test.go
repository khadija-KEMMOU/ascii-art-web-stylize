package handlers

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
)

// the handlers read templates/index.html and static/style.css relative to the root,
// but Go runs the tests from inside handlers/, so we move up one folder first
func TestMain(m *testing.M) {
	os.Chdir("..")
	os.Exit(m.Run())
}

// sends a fake request to a handler and returns what it answered
// (rec.Code is the status code, rec.Body is the page)
func send(handler http.HandlerFunc, method, target, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	if method == http.MethodPost {
		// tells the handler the body is form data, like a browser does
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	rec := httptest.NewRecorder() // collects the answer instead of sending it to a browser
	handler(rec, req)
	return rec
}

// builds the body a browser would send for the form
func form(text, banner string) string {
	return url.Values{"text": {text}, "banner": {banner}}.Encode()
}

func expectStatus(t *testing.T, rec *httptest.ResponseRecorder, want int) {
	t.Helper()
	if rec.Code != want {
		t.Errorf("status: got %d, want %d", rec.Code, want)
	}
}

func expectBodyContains(t *testing.T, rec *httptest.ResponseRecorder, want string) {
	t.Helper()
	if !strings.Contains(rec.Body.String(), want) {
		t.Errorf("the page should contain %q", want)
	}
}

// ---- GET / ----

func TestHomeOK(t *testing.T) {
	rec := send(Home, http.MethodGet, "/", "")
	expectStatus(t, rec, http.StatusOK)
	expectBodyContains(t, rec, "<form") // the page with the form
}

func TestHomeUnknownPath(t *testing.T) {
	// "/" matches every path, so Home must reject the others itself
	rec := send(Home, http.MethodGet, "/hello", "")
	expectStatus(t, rec, http.StatusNotFound)
}

func TestHomeWrongMethod(t *testing.T) {
	rec := send(Home, http.MethodPost, "/", "")
	expectStatus(t, rec, http.StatusMethodNotAllowed)
}

// ---- POST /ascii-art ----

func TestArtOK(t *testing.T) {
	rec := send(Art, http.MethodPost, "/ascii-art", form("123??", "standard"))
	expectStatus(t, rec, http.StatusOK)
	expectBodyContains(t, rec, "|_| |_____| |____/   (_)    (_)") // last visible row of the art
}

func TestArtKeepsTextAndBanner(t *testing.T) {
	rec := send(Art, http.MethodPost, "/ascii-art", form("hi", "shadow"))
	expectStatus(t, rec, http.StatusOK)
	expectBodyContains(t, rec, "hi</textarea>") // the text goes back in the textarea
	expectBodyContains(t, rec, `value="shadow" selected`)
}

func TestArtEmptyText(t *testing.T) {
	rec := send(Art, http.MethodPost, "/ascii-art", form("", "standard"))
	expectStatus(t, rec, http.StatusBadRequest)
	expectBodyContains(t, rec, "please type some text") // the message is shown
}

func TestArtUnknownBanner(t *testing.T) {
	rec := send(Art, http.MethodPost, "/ascii-art", form("hello", "nothing"))
	expectStatus(t, rec, http.StatusBadRequest)
}

func TestArtUnsupportedCharacter(t *testing.T) {
	rec := send(Art, http.MethodPost, "/ascii-art", form("caf\u00e9", "standard"))
	expectStatus(t, rec, http.StatusBadRequest)
}

func TestArtWrongMethod(t *testing.T) {
	// typing /ascii-art in the address bar sends a GET
	rec := send(Art, http.MethodGet, "/ascii-art", "")
	expectStatus(t, rec, http.StatusMethodNotAllowed)
}

// html/template must turn < and > into text, so the page can't be broken
func TestArtEscapesHTML(t *testing.T) {
	rec := send(Art, http.MethodPost, "/ascii-art", form("<Hello>", "standard"))
	expectStatus(t, rec, http.StatusOK)
	expectBodyContains(t, rec, "&lt;Hello&gt;")
	if strings.Contains(rec.Body.String(), "<Hello>") {
		t.Errorf("the text must be escaped, not written as HTML")
	}
}

// ---- GET /static/style.css ----

func TestStyleOK(t *testing.T) {
	rec := send(Style, http.MethodGet, "/static/style.css", "")
	expectStatus(t, rec, http.StatusOK)
}

func TestStyleWrongMethod(t *testing.T) {
	rec := send(Style, http.MethodPost, "/static/style.css", "")
	expectStatus(t, rec, http.StatusMethodNotAllowed)
}
