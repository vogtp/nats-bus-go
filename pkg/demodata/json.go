package demodata

import (
	"encoding/json"
	"fmt"
	"math/rand"
)

var (
	STUD_STAFF = []string{"stud", "staff"}
	FAK        = []string{"phil1", "phil2", "med", "theo", "ius"}
	STATUS     = []string{"ACTIVE", "INACTIVE", "DELETED"}
)

func (p *Person) Json() ([]byte, error) {
	return json.Marshal(p)
}

func (p Person) BusSubj() string {
	return fmt.Sprintf("oim.accounts.%s.%s", r(STUD_STAFF), r(FAK))
}

func r(els []string) string {
	return els[rand.Intn(len(els))]
}
