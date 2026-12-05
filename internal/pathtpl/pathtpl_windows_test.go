package pathtpl

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/vinicgobbi/spotdown/internal/track"
)

func TestRenderWindows(t *testing.T) {
	home, _ := os.UserHomeDir()
	cases := []struct {
		tpl, base, want string
	}{
		// "\" separa pastas como "/".
		{`{artist}\{album}\{title}`, "", `Rick Astley\Whenever You Need Somebody\Never Gonna Give You Up.mp3`},
		{`{year}\`, "", `1987\Rick Astley, Convidado - Never Gonna Give You Up.mp3`},
		// Letra de drive e compartilhamento de rede ignoram a pasta base.
		{`D:\Musica\{title}`, `C:\base`, `D:\Musica\Never Gonna Give You Up.mp3`},
		{`D:/Musica/{title}`, `C:\base`, `D:\Musica\Never Gonna Give You Up.mp3`},
		{`\pc\musica\{title}`, `C:\base`, `\pc\musica\Never Gonna Give You Up.mp3`},
		{`{title}`, `D:\Musica`, `D:\Musica\Never Gonna Give You Up.mp3`},
		{`~\M\{title}`, "", filepath.Join(home, "M", "Never Gonna Give You Up.mp3")},
	}
	for _, c := range cases {
		got, err := Render(c.tpl, sample, "mp3", Options{BaseDir: c.base})
		if err != nil {
			t.Fatalf("%q: %v", c.tpl, err)
		}
		if got != c.want {
			t.Errorf("%q:\n got %q\nwant %q", c.tpl, got, c.want)
		}
	}
}

func TestRenderWindowsReserved(t *testing.T) {
	tr := track.Track{Title: "Nul", Artists: []string{"Banda"}, Album: "Aux"}
	got, err := Render(`{artist}\{album}\{title}`, tr, "mp3", Options{})
	if err != nil {
		t.Fatal(err)
	}
	if want := `Banda\Aux_\Nul_.mp3`; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
