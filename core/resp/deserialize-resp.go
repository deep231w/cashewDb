package resp

import (
	"bytes"
	"errors"
	"fmt"
	"log"
	"strconv"
)

/*
DATA TYPES STARTS WITH:-

	SIMPLESTRING byte = '+'
	ERRORS       byte = '-'
	INTEGERS     byte = ':'
	BULKSTRINGS  byte = '$'
	ARRAYS       byte = '*'
	NULL         byte = '_'

*/

/*
	EXAMPLE RESPED DATA :=
		deserialized data:  *2\r\n$3\r\nlsl\r\n$2\r\nls\r\n
		after serialize: ["lsl","ls"]
*/
var errInvalidSimpleString = errors.New("invalid simple string")
var errInvalidBulkString = errors.New("invlaid bulk string")
var errInvalidErrors = errors.New("invlaid simple errors")
var errInvalidIntegers = errors.New("invalid integers")
var errInvalidArrays = errors.New("invalid arrays")

type RespDeserializer struct{}

func NewRespDeserializer() RespDeserializer {
	return RespDeserializer{}
}

func (rd RespDeserializer) DeserializeData(data []byte) (*RespDataType, error) {
	var result *RespDataType
	var err error
	switch data[0] {
	case SIMPLESTRING:
		result, _, err = rd.SimpleString(data,0)
	case ERRORS:
		result, _, err = rd.SimpleErrors(data,0)
	case INTEGERS:
		result, _, err = rd.Integers(data,0)
	case BULKSTRINGS:
		result, _, err = rd.BulkString(data, 0)
	case ARRAYS:
		result, _, err = rd.Arrays(data, 0)
	case NULL:

	}

	return result, err
}

func (rd RespDeserializer) SimpleString(data []byte, start int) (*RespDataType, int, error) {
	if data[start] != SIMPLESTRING{
		return nil,-1,errInvalidSimpleString
	}
	crlfIdx:= bytes.Index(data[start:], []byte("\r\n"))
	
	return &RespDataType{Value: string(data[start+1:start+crlfIdx]), Type: SIMPLESTRING}, start+crlfIdx+2, nil
}

func (rd RespDeserializer) SimpleErrors(data []byte, start int) (*RespDataType, int, error) {
	if data[start] != ERRORS {
		return nil, -1, errInvalidErrors
	}
	clrfIdx:= bytes.Index(data[start:], []byte("\r\n"))

	return &RespDataType{Value: string(data[start+1:clrfIdx+start]), Type: ERRORS}, start+clrfIdx+2, nil
}

func (rd RespDeserializer) Integers(data []byte, start int) (*RespDataType, int, error) {
	if data[start] != INTEGERS {
		return  nil, -1, errInvalidIntegers
	}
	fmt.Printf("data in integers is: %q, start is : %d\n", string(data), start)
	crlfIdx:= bytes.Index(data[start:], []byte("\r\n"))
	actualInteger, err := strconv.Atoi(string(data[start+1:crlfIdx+start]))
	if err != nil {
		log.Printf("error during converting to string in Integers deserializer !!\n")
		return  nil, start+crlfIdx+2, nil
	}
	return &RespDataType{Value: actualInteger, Type: INTEGERS}, start+crlfIdx+2, nil
}

// $<length>\r\n<element>\r\n
func (rd RespDeserializer) BulkString(data []byte, start int) (*RespDataType, int, error) {
	fmt.Printf("inside bulkstring: %q\n", data[start:])

	if data[start] != BULKSTRINGS {
		fmt.Println("Error 1 in string type check $ missing!!")
		return nil, -1, errInvalidBulkString
	}

	crlfIdx := bytes.Index(data[start:], []byte("\r\n"))
	fmt.Println("clrfidx- ", crlfIdx)
	lengthOfelement, err := strconv.Atoi(string(data[start+1:crlfIdx+start]))
	if lengthOfelement <= 0 {
		return &RespDataType{Value: "",Type: BULKSTRINGS}, start+1+2+2 , nil
	} 
	if err != nil {
		log.Printf("error during convert ,  in bulkstring !! , data : %q ,crlfidx : %v , lengthofElement : %v\n", data,crlfIdx,lengthOfelement)
		return nil, -1, errInvalidBulkString
	} 

	pos := start+crlfIdx + 2
	fmt.Println("pos and crlfdx and lengthofarr is", pos, crlfIdx, lengthOfelement)
	tempData := data[pos : pos+lengthOfelement]


	return &RespDataType{Value: string(tempData), Type: BULKSTRINGS}, lengthOfelement + pos +2, nil
}

//*2\r\n*3\r\n:1\r\n:2\r\n:3\r\n*2\r\n+Hello\r\n-World\r\n

//nested array example := *2\r\n*3\r\n:1\r\n:2\r\n:3\r\n*2\r\n+Hello\r\n-World\r\n

// *<length-of-array(int)>\r\nelement1...elementN\r\n
func (rd RespDeserializer) Arrays(data []byte, start int) (*RespDataType, int, error) {
	if data[start] != ARRAYS {
		return nil, -1, errInvalidArrays
	}	
	fmt.Println("inside array deser----------------")
		fmt.Printf("Data is : %v\n",string(data))
	crlfIdx := bytes.Index(data[start:], []byte("\r\n"))
	if crlfIdx == -1 {
		fmt.Println("MIssing in clrf \\r\\n ")
	}
		fmt.Println("crlfidx: ", crlfIdx)

	lengthOfarr, err := strconv.Atoi(string(data[start+1:crlfIdx+start]))
	if err != nil {
		log.Println("Error during convert : ", err)
	}
	fmt.Printf("len of arr : %d\n", lengthOfarr)

	result := make([]*RespDataType, lengthOfarr)

	deserialesedFuncs := map[byte]func([]byte, int) (*RespDataType, int, error){
		SIMPLESTRING: rd.SimpleString,
		ERRORS:       rd.SimpleErrors,
		INTEGERS:     rd.Integers,
		BULKSTRINGS:  rd.BulkString,
		ARRAYS:       rd.Arrays,
	}

	pos := start+crlfIdx + 2
	arrIdx := 0
	for arrIdx < lengthOfarr {
		deserialiseFunc, ok := deserialesedFuncs[data[pos]]
		if !ok {
			fmt.Printf("Error: not found data type pos is , %q\n", string(data[pos]))

			return nil, -1, fmt.Errorf("Not found data type %v \n", string(data[pos]))
		}
		fmt.Printf("old data : = %q , and pos is : %d\n", data, pos )

		newData := data[pos:]
		fmt.Printf("new data extrcted: = %q\n", newData)

		res, next, err := deserialiseFunc(data, pos)
		if err != nil {
			fmt.Println("Error: err in calling deserialise func ")

			return nil, -1, err
		}
		// fmt.Printf("res is : %+v, %q\n", res, res.Value.([]byte))

		result[arrIdx] = res
		pos = next
		fmt.Println("after it pos is : ---", pos)

		arrIdx++
	}

	for i, item := range result {
		fmt.Printf("[%d] Type: %c | Value: %q | Go Type: %T\n",
			i, item.Type, item.Value, item.Value)
	}
	return &RespDataType{Value: result, Type: ARRAYS}, pos, nil
}
