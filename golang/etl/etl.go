// Online Go compiler to run Golang program online
// Print "Try programiz.pro" message

package main
import (
    "fmt"
    "sync"
   )
type Extractor struct{
  name string
  count int
}
type Transformer struct{
    name string
    count int
}
type Loader struct{
    name string
    count int
}
func Extraction( exch chan Extractor, tfch chan Transformer ){
     for{
         v,ok := <- exch
     if ok{
         tf:=Transformer{
             name: v.name,
             count: v.count+1,
         }
         tfch <- tf
     }else{
         close(tfch)
         break
       }
     }
     
}
func Transformation(tfch chan Transformer,lrch chan Loader){
    for{
     v,ok := <- tfch
     if ok{
         
         lr:=Loader{
             name: v.name,
             count: v.count+1,
         }
          lrch <- lr
     }else{
          close(lrch)
          break
      }
    }
}
func Loaderf(lrch chan Loader,wg *sync.WaitGroup){
    for{
     v,ok := <- lrch
     if ok{
         v.count =v.count+1
         fmt.Println(v)
     }else{
         wg.Done()
          break;
      }
    }
}
func consumer(exch chan Extractor){
    for  i:=0;i<=10;i++{
      exch <- Extractor{
          name: fmt.Sprint(i),
          count: 0,
      }
    }
    close(exch)
}
func main() {
    chextractor:= make(chan Extractor)
    chtransformer := make(chan Transformer)
    chloader := make(chan Loader)
    
    var wg *sync.WaitGroup
    wg= &sync.WaitGroup{}
    wg.Add(1)
    go consumer(chextractor)
    go Extraction(chextractor,chtransformer)
    go Transformation(chtransformer,chloader)
    go Loaderf(chloader,wg)
    wg.Wait()
}