// Online Go compiler to run Golang program online
// Print "Try programiz.pro" message

package main
import (
    "fmt"
    )


type Model struct{
    money float64
    name  string
    oweinfo []Model
}

type SplitManager struct{
    sm  map[string][]Model
}

func (sm *SplitManager) AddMembers( members []string ,group string){
    
    memberInfo := []Model{}
    for i:=0;i<len(members);i++{
        gm:=[]Model{}
        m:=Model{
            name: members[i],
            money: 0,
            oweinfo: gm,
        }
        for j:=0;j<len(members);j++{
            if j==i{
                continue;
            }
            temp:=Model{
            name: members[j],
            money: 0,
          }
          gm=append(gm,temp)
        }
        m.oweinfo=gm
        memberInfo=append(memberInfo,m)
    }
    sm.sm[group]=memberInfo
}

var sm *SplitManager

func (sm *SplitManager) AddExpense(gname string,memberName string,amount float64){
    
    mInfos,ok := sm.sm[gname]
    if !ok{
        return
    }
    amountSplited := amount/float64(len(mInfos))
    for i:=0;i<len(mInfos);i++ {
        if mInfos[i].name == memberName {
            mInfos[i].money=mInfos[i].money+(float64(len(mInfos))-1) * amountSplited
            for j:=0;j<len(mInfos[i].oweinfo);j++ {
                mInfos[i].oweinfo[j].money = mInfos[i].oweinfo[j].money + amountSplited
            }
        }else{
            mInfos[i].money=mInfos[i].money-amountSplited
            for j:=0;j<len(mInfos[i].oweinfo);j++ {
                if mInfos[i].oweinfo[j].name == memberName {
                mInfos[i].oweinfo[j].money = mInfos[i].oweinfo[j].money - amountSplited
                }
               
            }
        }
    }
    sm.sm[gname]= mInfos
}
func Initialize() *SplitManager{
    if(sm==nil){
        m := make(map[string][]Model)
        return &SplitManager{
            sm: m,
        }
    }
    return sm
    
}
func main() {
   sm:=Initialize()
   members:=[]string{"a","b","c"}
   sm.AddMembers(members,"1")
   sm.AddExpense("1","a",75)
   fmt.Println(sm.sm["1"])
   
}