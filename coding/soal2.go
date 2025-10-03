package main

import (
	"fmt"
	"strings"
)

func TopK(words []string, k int) []string {
	result := []string{}
	mapWords := map[string]int{}
	for _, word := range words {
		mapWords[strings.ToLower(word)]++
	}
	for word, count := range mapWords {
		if len(result) <= k {
			result = append(result, word)
		}
		for i := 0; i < len(result); i++ {
			if count > mapWords[result[i]] {
				result[i] = word
				break
			} else if count == mapWords[result[i]] {
				if strings.Compare(word, result[i]) < 0 {
					result[i] = word
					break
				}
			}
		}
	}
	return result
}

func Soal2() {
	fmt.Println("Top K Frequent Words:", TopK([]string{"i", "love", "leetcode", "i", "love", "coding"}, 2))
	fmt.Println("Top K Frequent Words:", TopK([]string{"the", "day", "is", "sunny", "the", "the", "the", "sunny", "is", "is"}, 4))
}
