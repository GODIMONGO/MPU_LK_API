package mpulk_test

import (
	"context"
	"errors"
	"fmt"
	"log"

	mpulk "github.com/GODIMONGO/MPU_LK_API"
)

func ExampleClient_Login() {
	c := mpulk.New()

	tokens, err := c.Login(context.Background(), "user@example.com", "secret")
	switch {
	case errors.Is(err, mpulk.ErrInvalidCredentials):
		log.Fatal("неверный логин или пароль")
	case err != nil:
		var pwExp *mpulk.PasswordExpiredError
		if errors.As(err, &pwExp) {
			log.Fatalf("истёк пароль в домене %s", pwExp.ADDomain)
		}
		log.Fatal(err)
	}

	fmt.Println("legacy token:", tokens.Token != "")

	user, err := c.GetUser(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s %s\n", user.Surname, user.Name)
}
