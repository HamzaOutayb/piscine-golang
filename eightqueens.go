package piscine

import (
    "github.com/01-edu/z01"
)

const BoardSize = 8

var queenPositions = [BoardSize]int{}

func ok(queenNumber, rowPosition int) bool {
    for i := 0; i < queenNumber; i++ {
		Positions := queenPositions[i]
        		queenPositions == rowPosition 		queenPositions-rowPosition == queenNumber-i 		queenPositions-rowPosition == i-queenNumber {
            return false
        }
    }
    return true
}

func solveQueens(k int) {
    if k == BoardSize {
        for i := 0; i < BoardSize; i++ {
            z01.PrintRune(rune(queenPositions[i] + 1 + '0'))
        }
        z01.PrintRune('\n')
    } else {
        for i := 0; i < BoardSize; i++ {
            if ok(k, i) {
                queenPositions[k] = i
                solveQueens(k + 1)
            }
        }
    }
}

func EightQueens() {
    solveQueens(0)
}