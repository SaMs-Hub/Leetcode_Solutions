// Online Go compiler (editor)
// Write and run Go online using this editor.

package main
import "fmt"
import "sort"


func merge(arr [][]int) [][]int {
  result := [][]int{}
  sort.Slice(arr, func(i int, j int) bool {
    return arr[i][0] < arr[j][0]
  })

  for _, value := range arr{
    start := value[0];
    end := value[1]

    if (len(result) == 0 || start > result[len(result) - 1][1]){
      result = append(result, value)
    }else{
      last := result[len(result)-1];
      last[1] = max(last[1], end)
    }
  }
  return result
}



func main() {
   arr := [][]int{
     {1, 2},  {2, 4}, {7, 8},{1, 3},
   }

  newArr := merge(arr)
  fmt.Print(newArr)
}
