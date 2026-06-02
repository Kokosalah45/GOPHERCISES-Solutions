package array

type ReduceFunc[ACC any, ITEM any] func(acc ACC, curr ITEM, index int, arr []ITEM) ACC

func Reduce[ACC any, ITEM any](arr []ITEM, reduceFunc ReduceFunc[ACC, ITEM], initialValue ACC) ACC {

	acc := initialValue
	for i, item := range arr {
		acc = reduceFunc(acc, item, i, arr)
	}

	return acc

}
