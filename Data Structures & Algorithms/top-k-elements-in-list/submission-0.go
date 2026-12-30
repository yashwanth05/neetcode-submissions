func topKFrequent(nums []int, k int) []int {
    mp := make(map[int]int)

    for _, v := range nums {
        mp[v]++
    }

    keys := make([]int, 0, len(mp))

    for key := range mp {
        keys = append(keys, key)
    }

    sort.Slice(keys, func(i, j int) bool {
        return mp[keys[i]] > mp[keys[j]]
    })

    return keys[:k]
}