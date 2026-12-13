# gJson
A simple golang library for parsing json with comments

# How to use this library
To add this library run
```bash
go get https://github.com/Jackc11i/gjson
```

## Code Example
**To parse from a file**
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
	parser, err := gsjon.CreateJsonParserFromFile("config.json")
	if err != nil {
		log.Fatalf("Failed to read file: %v", err)
	}

	var cfg Config
	if err := parser.Unmarshal(&cfg); err != nil {
		log.Fatalf("Failed to parse JSON: %v", err)
	}

	fmt.Printf("Loaded Config: %+v\n", cfg)
}
```

**To parse from source**
```go
package main

import (
	"fmt"
	"log"
)

type ServerConfig struct {
	Host    string   `json:"host"`
	Port    int      `json:"port"`
	SSL     bool     `json:"ssl"`
	Allowed []string `json:"allowed_ips"`
}

func main() {
	src := `{
		// Primary server endpoint
		"host": "0.0.0.0",
		"port": 8443,
		/* TLS enabled */
		"ssl": true,
		"allowed_ips": ["10.0.0.1", "192.168.1.10"]
	}`

	parser := CreateJsonParserFromSrc(src)

	var cfg ServerConfig
	if err := parser.Unmarshal(&cfg); err != nil {
		log.Fatalf("Parse error: %v", err)
	}

	fmt.Printf("Parsed Struct: %+v\nn", cfg)
}
```

**Example of how to use Marshal**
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
