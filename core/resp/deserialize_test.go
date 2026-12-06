package resp

import (
	"fmt"
	"reflect"
	"testing"
)

func TestDeserializer(t *testing.T) {
	inputs := []struct {
		Data string
		Type byte
	}{
		{Data: "+OK\r\n", Type: SIMPLESTRING},
		{Data: "-Error message\r\n", Type: ERRORS},
		{Data: "$0\r\n\r\n", Type: BULKSTRINGS},
		{Data: "+hello world\r\n", Type: SIMPLESTRING},
		{Data: "*1\r\n$4\r\nping\r\n", Type: ARRAYS},
		{Data: "*2\r\n$4\r\necho\r\n$11\r\nhello world\r\n", Type: ARRAYS},
		{Data: "*2\r\n$3\r\nget\r\n$3\r\nkey\r\n", Type: ARRAYS},
		
		{Data: "*2\r\n\r\n", Type: ARRAYS},
		{Data: "*2\r\n*3\r\n:1\r\n:2\r\n:3\r\n*2\r\n+Hello\r\n-World\r\n", Type: ARRAYS},
	}

	expectedResult := []struct {
		Data interface{}
		Type byte
	}{
		{Data: "OK", Type: SIMPLESTRING},
		{Data: "Error message", Type: ERRORS},
		{Data: "", Type: BULKSTRINGS},
		{Data: "hello world", Type: SIMPLESTRING},
		{Data: []*RespDataType{{Value: "ping", Type: BULKSTRINGS}}, Type: ARRAYS},
		{Data: []*RespDataType{{Value: "echo", Type: BULKSTRINGS}, {Value: "hello world", Type: BULKSTRINGS}}, Type: ARRAYS},
		{Data: []*RespDataType{{Value: "get", Type: BULKSTRINGS}, {Value: "key", Type: BULKSTRINGS}}, Type: ARRAYS},
		
		{Data: nil, Type: ARRAYS},
		{Data: []*RespDataType{{Value: []*RespDataType{{Value: 1, Type: INTEGERS}, {Value: 2, Type: INTEGERS}, {Value: 3, Type: INTEGERS}}, Type: ARRAYS}, {Value: []*RespDataType{{Value: "Hello", Type: SIMPLESTRING}, {Value: "World", Type: ERRORS}}, Type: ARRAYS}}, Type: ARRAYS},

	}
	testDeserializer := NewRespDeserializer()

	deserializeFuncs := map[byte]func([]byte, int) (*RespDataType, int, error){
		SIMPLESTRING: testDeserializer.SimpleString,
		ERRORS:       testDeserializer.SimpleErrors,
		INTEGERS:     testDeserializer.Integers,
		BULKSTRINGS:  testDeserializer.BulkString,
		ARRAYS:       testDeserializer.Arrays,
	}

	for i, v := range inputs {
		t.Log(i)

		var res *RespDataType
		var err error
		switch v.Type {
		case SIMPLESTRING:
			res, _, err = deserializeFuncs[SIMPLESTRING]([]byte(v.Data), 0)
		case BULKSTRINGS:
			res, _, err = deserializeFuncs[BULKSTRINGS]([]byte(v.Data), 0)
		case ERRORS:
			res, _, err = deserializeFuncs[ERRORS]([]byte(v.Data), 0)
		case ARRAYS:
			res, _, err = deserializeFuncs[ARRAYS]([]byte(v.Data), 0)
		}

		if res == nil {
			res = &RespDataType{Value: nil, Type: v.Type}
		}

		if err != nil {
			t.Logf("Error :  deserialising index %v, %v : %v", i, v.Data, err)
		}
		if !reflect.DeepEqual(expectedResult[i].Data, res.Value) {
			fmt.Printf("type of res.value is : %T\n", res.Value)
			printRespValue(expectedResult[i].Data, "expected data")
			printRespValue(res.Value, "actual data")
			t.Fatalf("For input %v, expected %+v, got %+v", v.Data, expectedResult[i].Data, res.Value)
		}

		if res.Type != expectedResult[i].Type {
			t.Fatalf("For input %v, expected type %v, got %v", v.Data, expectedResult[i].Type, res.Type)
		}
	}
}

func printRespValue(value interface{}, ctx string) {
	fmt.Println("ctx: ", ctx)
    switch v := value.(type) {
    case []*RespDataType:
        for i, item := range v {
			if item.Type == ARRAYS {
				fmt.Println("inside nested ")
				nestedArr:= item.Value.([]*RespDataType)
				for idx, nestedItem := range nestedArr {
					fmt.Println("inside nested arr, index: ", idx)
					printRespValue(nestedItem, "in NestedArr")
				}
				continue;
			}
            fmt.Printf("ctx :%s , [%d] %+v\n",ctx, i, *item)
        }
    case *RespDataType:
        fmt.Printf("%+v\n", *v)
    default:
        fmt.Printf("Value: %#v | Type: %T\n", v, v)	
    }
}
// func TestDeserializeData(t *testing.T) {
// 	tests := []struct {
// 		name     string
// 		input    string
// 		expected *RespDataType
// 		wantErr  bool
// 	}{
// 		// Simple strings
// 		{
// 			name:  "simple string",
// 			input: "+OK\r\n",
// 			expected: &RespDataType{
// 				Value: []byte("OK"),
// 				Type:  SIMPLESTRING,
// 			},
// 		},
// 		{
// 			name:  "simple string with spaces",
// 			input: "+hello world\r\n",
// 			expected: &RespDataType{
// 				Value: []byte("hello world"),
// 				Type:  SIMPLESTRING,
// 			},
// 		},
// 		{
// 			name:  "empty simple string",
// 			input: "+\r\n",
// 			expected: &RespDataType{
// 				Value: []byte{},
// 				Type:  SIMPLESTRING,
// 			},
// 		},

// 		// Errors
// 		{
// 			name:  "simple error",
// 			input: "-ERR unknown command\r\n",
// 			expected: &RespDataType{
// 				Value: "ERR unknown command",
// 				Type:  ERRORS,
// 			},
// 		},
// 		{
// 			name:  "error without message",
// 			input: "-ERR\r\n",
// 			expected: &RespDataType{
// 				Value: "ERR",
// 				Type:  ERRORS,
// 			},
// 		},

// 		// Integers
// 		{
// 			name:  "positive integer",
// 			input: ":1000\r\n",
// 			expected: &RespDataType{
// 				Value: 1000,
// 				Type:  INTEGERS,
// 			},
// 		},
// 		{
// 			name:  "negative integer",
// 			input: ":-100\r\n",
// 			expected: &RespDataType{
// 				Value: -100,
// 				Type:  INTEGERS,
// 			},
// 		},
// 		{
// 			name:  "zero integer",
// 			input: ":0\r\n",
// 			expected: &RespDataType{
// 				Value: 0,
// 				Type:  INTEGERS,
// 			},
// 		},

// 		// Bulk strings
// 		{
// 			name:  "bulk string",
// 			input: "$4\r\nping\r\n",
// 			expected: &RespDataType{
// 				Value: []byte("ping"),
// 				Type:  BULKSTRINGS,
// 			},
// 		},
// 		{
// 			name:  "bulk string with spaces",
// 			input: "$11\r\nhello world\r\n",
// 			expected: &RespDataType{
// 				Value: []byte("hello world"),
// 				Type:  BULKSTRINGS,
// 			},
// 		},
// 		{
// 			name:  "empty bulk string",
// 			input: "$0\r\n\r\n",
// 			expected: &RespDataType{
// 				Value: []byte{},
// 				Type:  BULKSTRINGS,
// 			},
// 		},

// 		// Arrays
// 		{
// 			name:  "array with one element",
// 			input: "*1\r\n$4\r\nping\r\n",
// 			expected: &RespDataType{
// 				Value: []*RespDataType{
// 					{Value: []byte("ping"), Type: BULKSTRINGS},
// 				},
// 				Type: ARRAYS,
// 			},
// 		},
// 		{
// 			name:  "array with two elements",
// 			input: "*2\r\n$4\r\necho\r\n$11\r\nhello world\r\n",
// 			expected: &RespDataType{
// 				Value: []*RespDataType{
// 					{Value: []byte("echo"), Type: BULKSTRINGS},
// 					{Value: []byte("hello world"), Type: BULKSTRINGS},
// 				},
// 				Type: ARRAYS,
// 			},
// 		},
// 		{
// 			name:  "redis GET command",
// 			input: "*2\r\n$3\r\nget\r\n$3\r\nkey\r\n",
// 			expected: &RespDataType{
// 				Value: []*RespDataType{
// 					{Value: []byte("get"), Type: BULKSTRINGS},
// 					{Value: []byte("key"), Type: BULKSTRINGS},
// 				},
// 				Type: ARRAYS,
// 			},
// 		},
// 		{
// 			name:  "redis SET command",
// 			input: "*3\r\n$3\r\nset\r\n$3\r\nkey\r\n$5\r\nvalue\r\n",
// 			expected: &RespDataType{
// 				Value: []*RespDataType{
// 					{Value: []byte("set"), Type: BULKSTRINGS},
// 					{Value: []byte("key"), Type: BULKSTRINGS},
// 					{Value: []byte("value"), Type: BULKSTRINGS},
// 				},
// 				Type: ARRAYS,
// 			},
// 		},
// 		{
// 			name:  "empty array",
// 			input: "*0\r\n",
// 			expected: &RespDataType{
// 				Value: []*RespDataType{},
// 				Type:  ARRAYS,
// 			},
// 		},
// 		{
// 			name:  "nested array",
// 			input: "*2\r\n*1\r\n$4\r\nping\r\n*1\r\n$4\r\npong\r\n",
// 			expected: &RespDataType{
// 				Value: []*RespDataType{
// 					{
// 						Value: []*RespDataType{
// 							{Value: []byte("ping"), Type: BULKSTRINGS},
// 						},
// 						Type: ARRAYS,
// 					},
// 					{
// 						Value: []*RespDataType{
// 							{Value: []byte("pong"), Type: BULKSTRINGS},
// 						},
// 						Type: ARRAYS,
// 					},
// 				},
// 				Type: ARRAYS,
// 			},
// 		},

// 		// Null (RESP3)
// 		{
// 			name:  "null",
// 			input: "_\r\n",
// 			expected: &RespDataType{
// 				Value: nil,
// 				Type:  NULL,
// 			},
// 		},

// 		// Invalid input
// 		{
// 			name:    "empty input",
// 			input:   "",
// 			wantErr: true,
// 		},
// 		{
// 			name:    "invalid prefix",
// 			input:   "?invalid\r\n",
// 			wantErr: true,
// 		},
// 		{
// 			name:    "incomplete simple string",
// 			input:   "+OK",
// 			wantErr: true,
// 		},
// 		{
// 			name:    "invalid integer",
// 			input:   ":abc\r\n",
// 			wantErr: true,
// 		},
// 		{
// 			name:    "invalid bulk string length",
// 			input:   "$abc\r\nhello\r\n",
// 			wantErr: true,
// 		},
// 		{
// 			name:    "truncated bulk string",
// 			input:   "$10\r\nhello\r\n",
// 			wantErr: true,
// 		},
// 		{
// 			name:    "invalid array length",
// 			input:   "*abc\r\n",
// 			wantErr: true,
// 		},
// 		{
// 			name:    "truncated array",
// 			input:   "*2\r\n$3\r\nget\r\n",
// 			wantErr: true,
// 		},
// 	}

// 	rd := NewRespDeserializer()

// 	for _, tt := range tests {
// 		t.Run(tt.name, func(t *testing.T) {
// 			got, err := rd.DeserializeData([]byte(tt.input))

// 			if tt.wantErr {
// 				if err == nil {
// 					t.Fatalf("expected error, got nil")
// 				}
// 				return
// 			}

// 			if err != nil {
// 				t.Fatalf("unexpected error: %v", err)
// 			}

// 			if !reflect.DeepEqual(tt.expected, got) {
// 				t.Errorf(
// 					"\nInput:    %q\nExpected: %#v\nGot:      %#v",
// 					tt.input,
// 					tt.expected,
// 					got,
// 				)
// 			}
// 		})
// 	}
// }
