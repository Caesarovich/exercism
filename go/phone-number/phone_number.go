package phonenumber

import (
	"fmt"
	"regexp"
	"errors"
)

func Number(phoneNumber string) (string, error) {
	re := regexp.MustCompile(`\D`)
	number := re.ReplaceAllString(phoneNumber, "")
	
	if len(number) == 11 && number[0] == '1' {
		number = number [1:]
	}
	if len(number) != 10 {
		return "", errors.New("Invalid phone number length")
	}
	if number[0] < '2' {
		return "", errors.New("Invalid area code")
	}
	if number[3] < '2' {
		return "", errors.New("Invalid exchange code")
	}
	
	return number, nil
}

func AreaCode(phoneNumber string) (string, error) {
	number, err := Number(phoneNumber)
	
	if err != nil {
		return "", err
	}
	
	return number[0:3], nil
}

func Format(phoneNumber string) (string, error) {
	number, err := Number(phoneNumber)
	
	if err != nil {
		return "", err
	}
	
	return fmt.Sprintf("(%s) %s-%s", number[0:3], number[3:6], number[6:]), nil
}
