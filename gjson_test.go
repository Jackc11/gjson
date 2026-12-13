package gjson

import (
	"reflect"
	"testing"
)

const content = `
{
  "string": "example text",
  "number_integer": 42,
  "number_float": 3.4,
  "boolean_true": true,
  "boolean_false": false,
  "null_value": null,

  // This is comment

  "array": [
    "item",
    123,
    false,
    null,
    {
      "nested_object_in_array": "value"
    }
  ],
  "object": {
    "title": "Sample object",
    "count": 5,
    "enabled": true,
    "tags": [
      "json",
      /* And this is also a comment*/
      "example",
      "data"
    ]
  },
  "nested": {
    "level1": {
      "level2": {
        "level3": "deep value"
      }
    }
  },
  "empty_array": [],
  "empty_dict": {}
}
`

type Root struct {
	String        string         `json:"string"`
	NumberInteger int            `json:"number_integer"`
	NumberFloat   float64        `json:"number_float"`
	BooleanTrue   bool           `json:"boolean_true"`
	BooleanFalse  bool           `json:"boolean_false"`
	NullValue     any            `json:"null_value"`
	Array         []any          `json:"array"`
	Object        ObjectData     `json:"object"`
	Nested        NestedData     `json:"nested"`
	EmptyArray    []any          `json:"empty_array"`
	EmptyDict     map[string]any `json:"empty_dict"`
}

type ObjectData struct {
	Title   string   `json:"title"`
	Count   int      `json:"count"`
	Enabled bool     `json:"enabled"`
	Tags    []string `json:"tags"`
}

type NestedData struct {
	Level1 Level1Data `json:"level1"`
}

type Level1Data struct {
	Level2 Level2Data `json:"level2"`
}

type Level2Data struct {
	Level3 string `json:"level3"`
}

func TestUnmarshal(t *testing.T) {
	p := CreateJsonParserFromSrc(content)
	var root Root
	err := p.Unmarshal(&root)

	t.Run("TestParser", func(t *testing.T) {
		if err != nil {
			t.Fatalf("Unmarshal failed: %v", err)
		} else {
			t.Logf("Decoded Struct: %+v\n\n", root)
		}
	})
}

func TestMarshal(t *testing.T) {
	var expected = Root{
		String:        "example text",
		NumberInteger: 42,
		NumberFloat:   3.4,
		BooleanTrue:   true,
		BooleanFalse:  false,
		NullValue:     nil,
		Array: []any{
			"item",
			float64(123),
			false,
			nil,
			dict{
				"nested_object_in_array": "value",
			},
		},
		Object: ObjectData{
			Title:   "Sample object",
			Count:   5,
			Enabled: true,
			Tags: []string{
				"json",
				"example",
				"data",
			},
		},
		Nested: NestedData{
			Level1: Level1Data{
				Level2: Level2Data{
					Level3: "deep value",
				},
			},
		},
		EmptyArray: []any{},
		EmptyDict:  map[string]any{},
	}

	jsonStr := Marshal(expected, 2)
	var actual Root
	p := CreateJsonParserFromSrc(jsonStr)
	if err := p.Unmarshal(&actual); err != nil {
		t.Fatalf("Failed to unmarshal marshaled output: %v\nOutput was:\n%s", err, jsonStr)
	}
	if !reflect.DeepEqual(expected, actual) {
		t.Fatalf("Mismatch:\nExpected: %+v\nActual:   %+v", expected, actual)
	}
}
