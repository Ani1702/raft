package utils

import "fmt"

func ConvertToPorts(peers []string) []string {
	arr := make([]string, len(peers))

	for i, peer := range peers {
		arr[i] = fmt.Sprintf(":%s", peer)
	}

	return arr
}
