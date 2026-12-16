// create-user adds or resets a sorting-hat user. The password is read from the
// terminal (or stdin when piped) so it never lands in shell history.
//
//	APP_PROFILES=local go run ./cmd/create-user -username alice [-display-name "Alice"]
package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/diagon-alley-cabin/sorting-hat/api/adapter/models"
	"github.com/golibs-starter/golib"
	golibdata "github.com/golibs-starter/golib-data"
	"go.uber.org/fx"
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/term"
	"gorm.io/gorm"
)

func main() {
	username := flag.String("username", "", "username (required)")
	displayName := flag.String("display-name", "", "display name (defaults to username)")
	flag.Parse()

	name := strings.ToLower(strings.TrimSpace(*username))
	if name == "" {
		fail(errors.New("-username is required"))
	}

	password, err := readPassword()
	if err != nil {
		fail(err)
	}
	if len(password) < 8 || len(password) > 72 {
		fail(errors.New("password must be 8-72 characters"))
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		fail(err)
	}

	var db *gorm.DB
	app := fx.New(
		fx.NopLogger,
		golib.AppOpt(),
		golib.PropertiesOpt(),
		golib.LoggingOpt(),
		golibdata.DatasourceOpt(),
		fx.Populate(&db),
	)
	if err := app.Start(context.Background()); err != nil {
		fail(err)
	}
	defer app.Stop(context.Background())

	dn := strings.TrimSpace(*displayName)
	if dn == "" {
		dn = name
	}

	var user models.UserModel
	err = db.Where("username = ?", name).First(&user).Error
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		user = models.UserModel{Username: name, HashedPassword: string(hash), DisplayName: dn}
		if err := db.Create(&user).Error; err != nil {
			fail(err)
		}
		fmt.Printf("Created user %q (id %d)\n", user.Username, user.ID)
	case err != nil:
		fail(err)
	default:
		// Like a password change in the app: sessions started before the reset end.
		now := time.Now()
		if err := db.Model(&user).Updates(models.UserModel{HashedPassword: string(hash), DisplayName: dn, PasswordChangedAt: &now}).Error; err != nil {
			fail(err)
		}
		fmt.Printf("Updated password of user %q (id %d)\n", user.Username, user.ID)
	}
}

func readPassword() (string, error) {
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		line, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil && line == "" {
			return "", err
		}
		return strings.TrimRight(line, "\r\n"), nil
	}
	fmt.Fprint(os.Stderr, "Password: ")
	first, err := term.ReadPassword(fd)
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return "", err
	}
	fmt.Fprint(os.Stderr, "Confirm password: ")
	second, err := term.ReadPassword(fd)
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return "", err
	}
	if string(first) != string(second) {
		return "", errors.New("passwords do not match")
	}
	return string(first), nil
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "create-user:", err)
	os.Exit(1)
}
