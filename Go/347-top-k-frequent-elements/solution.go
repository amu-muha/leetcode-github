func topKFrequent(nums []int, k int) []int {
    freq := make(map[int]int)
    for _,val:= range nums{
        freq[val]++
    }
    numbers := []int{}

    for key:= range freq{
        numbers = append(numbers,key)
    }

    slices.SortFunc(numbers,func(a,b int)int{
        return freq[b] - freq[a]
    })

    return numbers[:k]

}