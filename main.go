// Command pimpbunny is a Silo metadata plugin for files downloaded from
// PimpBunny. The site turns automated visitors away, so the metadata comes from
// the file name, and from Pornhub when it lists a video with the same title.
package main

import (
	"context"
	_ "embed"
	"path"
	"strings"
	"time"

	"github.com/Silo-Server/silo-plugin-sdk/pkg/pluginsdk/runtime"

	"github.com/gamingeek999/silo-plugin-metadata-pimpbunny/internal/names"
	"github.com/gamingeek999/silo-plugin-metadata-pimpbunny/internal/pornhub"
	"github.com/gamingeek999/silo-plugin-metadata-pimpbunny/internal/provider"
)

var version string // set at build time

//go:embed manifest.json
var manifestJSON []byte

func main() {
	b := backend{pornhub.New(pornhub.Base, 600*time.Millisecond)}
	runtime.ServeManifestWithOptions(manifestJSON, version, runtime.CapabilityServers{
		MetadataProvider: &provider.Server{ID: "pimpbunny", Backend: b},
	})
}

const byHand = " (PimpBunny)"

type backend struct{ api *pornhub.Client }

// An ID is the title, after the Pornhub ID if there is one: "649b7f5a844cd|Title".
func (b backend) film(v *pornhub.Video, title string) *provider.Film {
	f := &provider.Film{}
	id := ""
	if v != nil {
		f, id = v.Film(), v.ID
	}
	f.ID, f.Title, f.Studios = id+"|"+title, title, []string{"PimpBunny"}
	return f
}

func (b backend) Find(ctx context.Context, name string) (*provider.Film, []*provider.Film, error) {
	n := names.Parse(name)
	if n.Title == "" {
		return nil, nil, nil
	}
	if !n.PimpBunny {
		// Nothing says this is from PimpBunny, but someone matching by hand may
		// know it is. The addition keeps the title from being an exact one, so
		// that Silo never picks this by itself or takes it for a rival.
		f := b.film(nil, n.Title)
		f.Title += byHand
		return nil, []*provider.Film{f}, nil
	}
	v, found, err := b.api.Find(ctx, names.Name{Title: n.Title, Source: n.Source})
	if err != nil {
		return nil, nil, err
	}
	var others []*provider.Film
	for i := range found {
		if v == nil || found[i].ID != v.ID {
			others = append(others, b.film(&found[i], strings.TrimSpace(found[i].Title)))
		}
	}
	return b.film(v, n.Title), others, nil
}

func (b backend) Get(ctx context.Context, id, file string) (*provider.Film, error) {
	ph, title, ok := strings.Cut(id, "|")
	if !ok || title == "" {
		return nil, nil
	}
	v, err := b.api.ByID(ctx, ph)
	if err != nil {
		return nil, err
	}
	f := b.film(v, title)
	f.ID = id
	if file != "" {
		pornhub.AddPerformer(f, performer(file))
	}
	return f, nil
}

// performer reads "Name/Title PimpBunny.mp4" and "Name - Title PimpBunny.mp4".
// A folder named in the title is surest: the prefix can be a studio.
func performer(file string) string {
	n := pornhub.FromPath(file)
	dir := path.Base(path.Dir(file))
	// Not a library folder such as "PB", or a subfolder such as "PORTRAIT".
	if len(dir) < 4 || strings.HasPrefix(dir, ".") || dir == strings.ToUpper(dir) {
		return n.Source
	}
	dir = strings.ReplaceAll(dir, "_", " ")
	if n.Source == "" || strings.Contains(names.Squash(n.Title), names.Squash(dir)) {
		return dir
	}
	return n.Source
}
