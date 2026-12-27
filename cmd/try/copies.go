package main

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"gehoer/internal/drill"
)

// copies lists the copies of what is saved, or puts one back
// (internal/drill/copies.go).
func copies(o options) error {
	var faults []error
	if o.mac {
		faults = append(faults, macCopies(o.restore))
	}
	if o.phone {
		faults = append(faults, phoneCopies(o.restore))
	}
	return errors.Join(faults...)
}

func macCopies(restore string) error {
	dir, err := saves()
	if err != nil {
		return err
	}
	c := drill.CopiesIn(dir)
	if restore == "" {
		all, err := c.List()
		for _, s := range all {
			fmt.Printf("Mac: copy %s, %d points, before %s\n",
				s.ID, s.XP, s.Before)
		}
		if err == nil && len(all) == 0 {
			fmt.Println("Mac: no copies yet")
		}
		return err
	}
	unlock, err := lock("install-Mac") // no install meanwhile
	if err != nil {
		return err
	}
	defer unlock()
	if pid, err := macPID(); err != nil || pid != 0 {
		return errors.Join(err, errors.New("the game is open on the Mac, "+
			"and would save over it: quit it first"))
	}
	if err := c.Restore(restore); err != nil {
		return err
	}
	fmt.Println("Mac: put back", restore)
	return nil
}

// phoneCopies asks the app on the phone, which alone reaches what it has
// saved: by a setting that only adb can make, read when the app starts.
func phoneCopies(restore string) error {
	p, err := findPhone()
	if err != nil {
		return err
	}
	const setting = "debug.gehoer.restore"
	if restore == "" {
		out, err := p.run(20*time.Second, "logcat", "-d")
		if err != nil {
			return err
		}
		none := true
		for line := range strings.Lines(out) {
			_, copy, ok := strings.Cut(line, "GEHOER: copy ")
			if ok {
				fmt.Print("phone: copy ", copy)
				none = false
			}
		}
		if none {
			_, err = p.shell("setprop", setting, "list")
			if err == nil { // ends only if it is behind others
				_, err = p.shell("am", "kill", appID)
			}
			fmt.Println("phone: Gehør tells of them when it next " +
				"starts. Leave it, open it, and ask again")
		}
		return err
	}
	if playing, err := p.playing(); err != nil || playing {
		return errors.Join(err, errors.New("the game is open on the "+
			"phone, and would save over it: leave it first"))
	}
	// the time tells this wish from the last
	wish := fmt.Sprintf("'%s %d'", restore, time.Now().Unix())
	if _, err := p.shell("setprop", setting, wish); err != nil {
		return err
	}
	// one that waits behind other apps ends, so that it starts anew
	if _, err := p.shell("am", "kill", appID); err != nil {
		return err
	}
	fmt.Println("phone:", restore, "is put back when Gehør is next opened")
	return nil
}
