package main

import (
  "bufio"
  "fmt"
  "os"
  "strconv"
)


func main() {
  f, err := os.Open("input")
  if err != nil {
    panic(err)
  }
  defer f.Close()

  numbers := make(map[int]int)

  sc := bufio.NewScanner(f)
  for sc.Scan() {
    line,_ := strconv.Atoi(sc.Text())

    numbers[line]++
  }

  topNums := [3]int{0,0,0}
  botNums := [3]int{0,0,0}

  for number, _ := range numbers {
    if numbers[number] > numbers[topNums[0]] {
      topNums[2] = topNums[1]
      topNums[1] = topNums[0]
      topNums[0] = number
    } else if numbers[number] > numbers[topNums[1]] {
      topNums[2] = topNums[1]
      topNums[1] = number
    } else if numbers[number] > numbers[topNums[2]] {
      topNums[2] = number
    }

    if numbers[botNums[0]] > numbers[number] || botNums[0] == 0 {
      botNums[2] = botNums[1]
      botNums[1] = botNums[0]
      botNums[0] = number
    } else if numbers[botNums[1]] > numbers[number] || botNums[1] == 0 {
      botNums[2] = botNums[1]
      botNums[1] = number
    } else if numbers[botNums[2]] > numbers[number] || botNums[2] == 0 {
      botNums[2] = number
    }
  }

  fmt.Println(topNums)
  fmt.Println(topNums[0] * topNums[1] * topNums[2])

  fmt.Println(botNums)
  fmt.Println(botNums[0] * botNums[1] * botNums[2])
}
