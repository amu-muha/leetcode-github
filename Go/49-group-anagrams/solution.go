func groupAnagrams(strs []string) [][]string {
    groups:= make(map[string][]string)
    for _,word := range strs{
        chars := strings.Split(word,"")
        sort.Strings(chars)

        key := strings.Join(chars,"")

        groups[key] = append(groups[key],word)
    }
     result := [][]string{}

    for _, group := range groups {
        result = append(result, group)
    }

    return result

}