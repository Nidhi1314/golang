//setup and data model
package main
import (
	"fmt"
	"net/http"
	"sync"
	"time"
)

type Result struct{
	Url string
	Status string
	Latency time.Duration
	Err error
}

//worker function
func main(){
	urls:=[]string{

	}
	fmt.Printf("started health check on %d targets...\n\n",len(urls))
	startTime:=time.Now()
	resultsChannel:=make(chan Result,len(urls))
	var wg sync.WaitGroup
}