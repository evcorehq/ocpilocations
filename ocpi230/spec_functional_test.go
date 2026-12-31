//go:build !unit && !integration

package ocpi230_test

import (
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"reflect"
	"regexp"
	"strings"
	"testing"

	types "github.com/evcorehq/ocpi230types"
	"github.com/evcorehq/ocpilocations/ocpi230"
)

// senderExamples and receiverExamples are the numbers of example URLs of each
// interface in the chapter.
const (
	senderExamples   = 7
	receiverExamples = 3
	allExamples      = -1
	urlGroup         = 1
	moduleName       = "/locations"
)

// TestSpecURLs reads every example URL of the Locations chapter that is not the
// URL of a PUT or a PATCH, and builds the same URL again.
func TestSpecURLs(t *testing.T) {
	t.Parallel()

	chapter, err := os.ReadFile("testdata/spec/mod_locations.asciidoc")
	if err != nil {
		t.Fatal(err)
	}

	sender, receiver, found := strings.Cut(
		string(chapter), "\n==== Receiver Interface\n",
	)
	if !found {
		t.Fatal("the chapter has no Receiver Interface")
	}

	checkURLs(t, sender, senderExamples, func(
		parsed *url.URL, path string,
	) (ocpi230.Request, error) {
		return ocpi230.ParseSender(http.MethodGet, path, parsed.Query())
	})
	checkURLs(t, receiver, receiverExamples, func(
		_ *url.URL, path string,
	) (ocpi230.Request, error) {
		return ocpi230.ParseReceiver(http.MethodGet, path, nil)
	})
}

// checkURLs checks each example URL in text, which has count of them.
func checkURLs(
	t *testing.T, text string, count int,
	parse func(parsed *url.URL, path string) (ocpi230.Request, error),
) {
	t.Helper()

	examples := regexp.MustCompile("`\\+(https://.*)\\+`").
		FindAllStringSubmatch(text, allExamples)
	if len(examples) != count {
		t.Errorf("got %d examples, want %d", len(examples), count)
	}

	for _, example := range examples {
		parsed, err := url.Parse(example[urlGroup])
		if err != nil {
			t.Fatal(err)
		}

		_, path, _ := strings.Cut(parsed.EscapedPath(), moduleName)

		got, err := parse(parsed, path)
		if err != nil {
			t.Errorf("%s: %v", parsed, err)

			continue
		}

		checkSameURL(t, got, parsed)
	}
}

// checkSameURL checks that the request has the URL want. The parameters can be
// in another order, and each date gets a "Z".
func checkSameURL(t *testing.T, got ocpi230.Request, want *url.URL) {
	t.Helper()

	endpoint, _, _ := strings.Cut(want.String(), moduleName)

	address, err := types.NewURL(endpoint + moduleName)
	if err != nil {
		t.Fatal(err)
	}

	text, err := got.URL(address)
	if err != nil {
		t.Fatal(err)
	}

	parsed, err := url.Parse(text)
	if err != nil {
		t.Fatal(err)
	}

	if parsed.Path != strings.TrimSuffix(want.Path, "/") ||
		!reflect.DeepEqual(parsed.Query(), withZones(want.Query())) {
		t.Errorf("got %s, want %s", parsed, want)
	}
}

// withZones returns query with a "Z" after each date.
func withZones(query url.Values) url.Values {
	for _, name := range []string{"date_from", "date_to"} {
		if query.Has(name) {
			query.Set(name, query.Get(name)+"Z")
		}
	}

	return query
}

// TestSpecPatches reads the example of each PATCH, with its body, and builds
// the same URL and body again.
func TestSpecPatches(t *testing.T) {
	t.Parallel()

	const (
		patchExamples = 4
		fileGroup     = 2
	)

	spec := os.DirFS("testdata/spec")

	chapter, err := fs.ReadFile(spec, "mod_locations.asciidoc")
	if err != nil {
		t.Fatal(err)
	}

	examples := regexp.MustCompile(
		`PATCH To URL: (\S+)\s+include::(\S+)\[]`,
	).FindAllStringSubmatch(string(chapter), allExamples)
	if len(examples) != patchExamples {
		t.Errorf("got %d examples, want %d", len(examples), patchExamples)
	}

	for _, example := range examples {
		body, err := fs.ReadFile(spec, example[fileGroup])
		if err != nil {
			t.Fatal(err)
		}

		checkPatch(t, example[urlGroup], body)
	}
}

// checkPatch checks that the PATCH with the body is the same after it is read.
func checkPatch(t *testing.T, address string, body []byte) {
	t.Helper()

	sent, err := url.Parse(address)
	if err != nil {
		t.Fatal(err)
	}

	_, path, _ := strings.Cut(sent.EscapedPath(), moduleName)

	got, err := ocpi230.ParseReceiver(http.MethodPatch, path, body)
	if err != nil {
		t.Fatalf("%s: %v", sent, err)
	}

	checkSameURL(t, got, sent)

	if got.Method() != http.MethodPatch || string(got.Body()) != string(body) {
		t.Errorf("got %s, %s", got.Method(), got.Body())
	}
}
