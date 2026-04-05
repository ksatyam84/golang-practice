package main

import (
	// "fmt"
	"fmt"
	"time"
)

type msgInfo struct{
	name string
	message string
	time *time.Time
}

type chatManager struct{
	chat map[string]map[string][]msgInfo
	groupChat map[string][]msgInfo
}

func Initialize() *chatManager{
     model := &chatManager{
		chat : make(map[string]map[string][]msgInfo),
		groupChat: make(map[string][]msgInfo),
	 }
	 return model
}

func (cm *chatManager)InitializeGroup(groupName string){
	_,ok:=cm.groupChat[groupName]
	if(!ok){
        cm.groupChat[groupName]=[]msgInfo{}
		return
	}
    fmt.Println("group already existed")
}

func main(){
	cm:=Initialize()
    cm.InitializeGroup("bros")
    t:=time.Now()
	cm.groupChat["bros"]=[]msgInfo{
		{
           name: "satyam",
		   message: "hi",
		   time: &t,
		},
	}

}
