# gJson
A simple golang library for parsing json with comments

# How to use this library
To add this library run
```bash
go get github.com/Jackc11/gjson@v0.1.0
```

## Code Example
**Example code of how to use function Unmarshal**
```go
package main

import (
	"fmt"
	"log"
	"os"
    "Jackc11i/gjson"
)

type Config struct {
	AppName string   `json:"app_name"`
	Port    int      `json:"port"`
	Debug   bool     `json:"debug"`
	Hosts   []string `json:"hosts"`
}

func main() {
	srcData, err := os.ReadFile("config.json")
	if err != nil {
		log.Fatalf("Failed to read file: %v", err)
	}

	var cfg Config
	if err := gjson.Unmarshal(srcData, &cfg); err != nil {
		log.Fatalf("Failed to parse JSON: %v", err)
	}

	fmt.Printf("Loaded Config: %+v\n", cfg)
}
```

**Example code of how to use Marshal**
```go
package main

import (
	"fmt"
)

type Profile struct {
	Bio     string `json:"bio"`
	Website string `json:"website"`
}

type Account struct {
	ID       int            `json:"id"`
	Username string         `json:"username"`
	Password string         `json:"-"` // Ignored by Marshal
	Active   bool           `json:"active"`
	Roles    []string       `json:"roles"`
	Profile  Profile        `json:"profile"`
	Metadata map[string]any `json:"metadata"`
	Nickname *string        `json:"nickname"` // nil pointer -> "null"
}

func main() {
	acc := Account{
		ID:       101,
		Username: "gopher_dev",
		Password: "super-secret-password",
		Active:   true,
		Roles:    []string{"admin", "editor"},
		Profile: Profile{
			Bio:     "Building custom parsers in Go",
			Website: "https://example.com",
		},
		Metadata: map[string]any{
			"login_count": 14,
			"verified":    true,
		},
		Nickname: nil,
	}

	prettyJSON := Marshal(acc, 2)
	fmt.Println(prettyJSON)
}
```
