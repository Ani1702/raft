package utils

import (
	"errors"
	"strconv"
)

func ConvertToIntArray(strArr []string) ([]int, error) {
	intArray := make([]int, len(strArr))

	for i, v := range strArr {
		p, err := strconv.Atoi(v)
		if err != nil {
			//println("Err: There are no peers specified")
			return []int{}, errors.New("no peers")
		}
		intArray[i] = p
	}

	return intArray, nil
}
