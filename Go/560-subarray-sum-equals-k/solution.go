func subarraySum(nums []int, k int) int {
    prefixMap := make(map[int]int)
    prefixMap[0] = 1

    answer := 0
    sum := 0

    for _, num := range nums {
        sum += num

        answer += prefixMap[sum-k]

        prefixMap[sum]++
    }

    return answer
}