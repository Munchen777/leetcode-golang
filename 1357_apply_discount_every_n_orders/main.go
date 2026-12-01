type Cashier struct {
    countCustomers int
    n int
    discount int
    amountPerProductMap map[int]int
}


func Constructor(n int, discount int, products []int, prices []int) Cashier {
    amountPerProductMap := make(map[int]int)

    for i := 0; i < len(products); i++ {
        amountPerProductMap[products[i]] = prices[i]
    }
    return Cashier{0, n, discount, amountPerProductMap}
}


func (this *Cashier) GetBill(product []int, amount []int) float64 {
    this.countCustomers++

    var total float64

    for i := 0; i < len(product); i++ {
        price := this.amountPerProductMap[product[i]]
        amount := amount[i]
        total += float64(price * amount)
    }

    if this.countCustomers % this.n == 0 {
        return total * float64(100 - this.discount) / 100.0
    }

    return total
}


/**
 * Your Cashier object will be instantiated and called as such:
 * obj := Constructor(n, discount, products, prices);
 * param_1 := obj.GetBill(product,amount);
 */
