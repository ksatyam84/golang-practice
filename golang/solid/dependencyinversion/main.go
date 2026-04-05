package main

// Depend on abstractions, not concrete implementations
type mysql struct{

}

func (m *mysql) save(data string){

}

type db interface{
	save(data string)
}


//easier to swap let say with mysql or mongodb