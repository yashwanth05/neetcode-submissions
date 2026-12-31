func maxProfit(prices []int) int {
	result := 0
	minPrice := prices[0]
	for i:=1; i<len(prices); i++ {
		if prices[i] > minPrice {
			result = max(result,prices[i] - minPrice)
		}
		minPrice = min(minPrice, prices[i])
	}
	return result
}
