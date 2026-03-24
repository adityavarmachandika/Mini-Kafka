package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"models"
	"net"
	"os"
	"strings"
)

const (
 HOST = "localhost"
 PORT = "4444"
 TYPE = "tcp"
)

func main() {

  reader:=bufio.NewReader(os.Stdin)

 tcpServer, err := net.ResolveTCPAddr(TYPE, HOST+":"+PORT)
 if err != nil {
  println("ResolveTCPAddr failed:", err.Error())
  os.Exit(1)
 }

 conn, err := net.DialTCP(TYPE, nil, tcpServer)
 if err != nil {
  println("Dial failed:", err.Error())
  os.Exit(1)
 }

 defer conn.Close()

 var userMessage models.Message
 for{
  // fmt.Scanf("%[^\n]",&userMessage.Msg)

  userMessage.Msg,_=reader.ReadString('\n')
  userMessage.Msg=strings.TrimSpace(userMessage.Msg)
  if userMessage.Msg=="KILL"{
    
    fmt.Println("producer killed")
    break
  }else{

    response:=make([]byte,1024)

    userMessage.Offset++
    response,err=json.Marshal(userMessage)
    _,err:= conn.Write(response)

    fmt.Println(userMessage)
    if err!=nil{
      log.Fatal(err)
    }
  }
 }
}