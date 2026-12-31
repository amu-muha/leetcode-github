func dailyTemperatures(temperatures []int) []int {

    answer := make([]int, len(temperatures))
    stack := []int{}

    for i := 0; i < len(temperatures); i++ {

        for len(stack) > 0 &&
            temperatures[i] > temperatures[stack[len(stack)-1]] {

            prev := stack[len(stack)-1]
            stack = stack[:len(stack)-1]

            answer[prev] = i - prev
        }

        stack = append(stack, i)
    }

    return answer
}