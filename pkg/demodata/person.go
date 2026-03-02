package demodata

import (
	"fmt"
	"log"
	"math/rand"
	"strings"
	"time"

	"github.com/sethvargo/go-diceware/diceware"

	"github.com/sethvargo/go-password/password"
)

type Person struct {
	MSKEY              uint   `gorm:"primarykey"`
	Email              string `gorm:"unique;not null"`
	EmailNew           string `gorm:"unique;not null"`
	Username           string `gorm:"unique;not null"` // Neu Benutzername (die erste 6 Stellen + 4 Ziffer)
	Vorname            string
	Nachname           string
	Geburtsdatum       time.Time
	Telefonnummer      string
	AaiId              string // AAI-ID (10-stellige 26 Buchstäbe ohne Ziffer, lower ASCII)
	P_UNIBAS_PUBLIC_ID string // P_UNIBAS_PUBLIC_ID (10-stellige 26 Buchstäbe ohne Ziffer, lower ASCII)
	SOURCE_ID          string // SOURCE_ID (6-stellige Zahl)
	StudID             string // Stud-ID (8-stellige Zahl)
	P_STUD_ID          string // P_STUD_ID (JJJJ-XXX-ZZZ)
	P_EMP_NO           string // P_EMP_NO (8-stellige Zahl)

}

func (p *Person) Anonymise() error {
	domain := "unibas.ch"
	prename := "prename"
	lastname := "lastname"

	p.Vorname = generateName(prename)
	p.Nachname = generateName(lastname)
	p.EmailNew = p.generateEmail(domain)
	p.Username = p.generateUsername()
	p.Geburtsdatum = randate()
	p.Telefonnummer = fmt.Sprintf("+42 79 %03d %02d %02d", rand.Int63n(899)+100, rand.Int63n(89)+10, rand.Int63n(89)+10)
	p.AaiId = generateCode(10, 0, 10, true)
	p.P_UNIBAS_PUBLIC_ID = generateCode(10, 0, 10, true)
	p.SOURCE_ID = generateCode(6, 0, 6, true)
	p.StudID = generateCode(8, 0, 8, true)
	p.P_EMP_NO = generateCode(8, 0, 8, true)
	p.P_STUD_ID = fmt.Sprintf("%v-%03d-%03d", p.Geburtsdatum.Year()+int(rand.Int63n(10))+18, rand.Int63n(899)+100, rand.Int63n(899)+100)
	return nil
}

func generateCode(length int, numDigits int, numSymbols int, noUpper bool) string {
	for {
		res, _ := password.Generate(length, numDigits, 0, noUpper, false)
		if Code(res) {
			return res
		}
	}
}

func (p *Person) generateUsername() string {
	l := 6
	prefix := strings.ReplaceAll(p.Nachname, "-", "")
	prefix = strings.ReplaceAll(prefix, ".", "")
	prefix = strings.ReplaceAll(prefix, "_", "")
	if len(prefix) < l {
		l = len(prefix)
	}
	prefix = p.Nachname[0:l]
	for i := 0; i < 1000; i++ {
		un := fmt.Sprintf("%s%04d", prefix, i)
		if Username(un) {
			return un
		}
	}
	return ""
}

func (p *Person) generateEmail(domain string) string {
	email := fmt.Sprintf("%s.%s@%s", p.Vorname, p.Nachname, domain)
	if Email(email) {
		return email
	}
	log.Printf("email not unique: %s", email)
	for i := 1; i < len(p.Vorname); i++ {
		email := fmt.Sprintf("%s.%s@%s", p.Vorname[0:i], p.Nachname, domain)
		if Email(email) {
			return email
		}
		log.Printf("email not unique: %s", email)
	}
	return email // generates a unique key error
}

func generateName(nane string) string {
	cnt := 1
	cnt += strings.Count(nane, "-")
	names, err := diceware.Generate(cnt)
	if err != nil {
		// cannot generate an error
		log.Fatalf("Diceware: %v", err)
	}
	return strings.Join(names, "-")
}

func (Person) TableName() string {
	return "persons"
}

func randate() time.Time {
	min := time.Date(1960, 1, 0, 0, 0, 0, 0, time.UTC).Unix()
	max := time.Date(2004, 12, 30, 0, 0, 0, 0, time.UTC).Unix()
	delta := max - min

	sec := rand.Int63n(delta) + min
	return time.Unix(sec, 0)
}
