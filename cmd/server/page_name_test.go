package main

// The player's name belongs to the account, as the progress does. On a
// machine that pupils share, the next one must not get the last one's:
// it is what the teacher sees.

import "testing"

// sharedScript is one browser that two pupils use. Kari makes an
// account there and signs out. Then the next pupil signs in to an
// account from before, or makes a new one when there is no code. It
// prints the name in the browser at sign-out, and afterwards the name
// there and on the server. Its arguments: the server and the code.
const sharedScript = `
const [base, code] = args;
const nameHeld = async (okt) => {
  const res = await net(base + "/gehoer-lagring/framgang",
    { headers: { Authorization: "Bearer " + okt } });
  return (await res.json()).namn ?? "";
};
kept.set(PROGRESS, "browser");
const page = await import("./account.mjs");
page.setPlayerName("Kari");
await page.makeCode();
if (!await page.signOut()) throw new Error("still signed in");
const left = page.playerName();
if (code) await page.signInWithCode(code);
else await page.makeCode();
await page.send();
print({ left, browser: page.playerName(),
  server: await nameHeld(kept.get("gehoer-okt")) });
`

// names is what sharedScript prints.
type names struct {
	Left    string `json:"left"` // in the browser at sign-out
	Browser string `json:"browser"`
	Server  string `json:"server"`
}

func TestPageNameIsTheAccounts(t *testing.T) {
	const path = "/gehoer-lagring/framgang"
	files := map[string]string{progressKey: "server"}
	for _, c := range []struct {
		name string
		held map[string]any // what the next pupil's account holds
		want names
	}{
		{"an account with a name", map[string]any{"namn": "Ola",
			"filer": files}, names{"", "Ola", "Ola"}},
		{"a name and nothing played", map[string]any{"namn": "Ola",
			"filer": map[string]string{}}, names{"", "Ola", "Ola"}},
		{"an account without a name", map[string]any{"filer": files},
			names{}},
		{"a new account", nil, names{}},
	} {
		x := newTester(t)
		code := ""
		if c.held != nil {
			made := x.oldAccount("")
			w := x.do("PUT", path, made.Session, c.held)
			x.wantStatus("framgang", w, 204)
			code = made.Code
		}
		got := runPage[names](t, sharedScript, x.faulty().URL, code)
		if got != c.want {
			t.Errorf("%s: %+v, want %+v", c.name, got, c.want)
		}
	}
}
