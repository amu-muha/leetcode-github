func longestConsecutive(nums []int) int {
    numSet := make(map[int]struct{})

  for _,num := range nums{
    numSet[num] = struct{}{}
  }
    answer := 0
  for num := range numSet{
    if _,exist := numSet[num-1]; !exist{

        current := num
        count := 1

        for {
            if _,exist := numSet[current + 1]; !exist{
                break
            }
             current ++
            count ++
        } 
       

        if count > answer{
            answer = count
        }
    }
  }

  return answer
}