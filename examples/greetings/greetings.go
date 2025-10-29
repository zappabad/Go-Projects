package greetings

import (
	"errors"
	"fmt"
)

func Hi(name string) (string, error) {
	if name == "" {
		return "", errors.New("name is empty string")
	}
	message := fmt.Sprintf("Hi, %v! Welcome!", name)
	return message, nil
}

func ListHis(names []string) (map[string]string, error) {
	if len(names) == 0 {
		return nil, errors.New("names slice is empty")
	}
	messages := make(map[string]string)

	for index, name := range names {
		message, err := Hi(name)
		if err == nil {
			messages[name] = message
		} else {
			return messages, errors.Join(err, fmt.Errorf("error at index %d for name %q: %w", index, name, err))
		}
	}
	return messages, nil
}
