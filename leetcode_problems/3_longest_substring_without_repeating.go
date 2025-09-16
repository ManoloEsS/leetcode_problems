package leetcode

// Longest substring without repeating characters
// sliding window approach
// complexity O(n)
func lengthOfLongestSubstring(s string) int {
	//map that keeps track of the letters that have appeared and the index in which they appeared +1
	charToNextIndex := make(map[byte]int)
	//keep track of the longest substring's length
	maxLen := 0
	//left limit
	left := 0

	//main loop while the right limit is smaller than the max length
	for right := 0; right < len(s); right++ {
		//if the char at right is already in the map the left limit moves
		//to the saved index (the char's position + 1)
		if previous, ok := charToNextIndex[s[right]]; ok {
			left = max(left, previous)
		}
		//check if current window's length is longer than saved longest substring
		maxLen = max(maxLen, right-left+1)
		//save the char and it's index + 1 in the map for future reference
		charToNextIndex[s[right]] = right + 1
	}

	//we return the max substring
	return maxLen
}

// helper function to determine the next position of the left limit
// so that it always slides forward (in case the key's value is behind the current postion)
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

