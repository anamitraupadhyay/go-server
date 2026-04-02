package main

import (
	"bufio"
	"io"
	"net"
)

// a custom struct for the conn? or maybe idk that has the buffio.reader and io.writer
// maybe separately that is the issue

type connection struct{
	// this is the connection having buffio io reader writer
	buffioreader *buffio.Reader;
	iowriter *io.Writer;
	// this has the reader writer both - am i sure as the newreader will require the io.reader
	ioreader *io.Reader
}
func NewConnection(con *connection) *connection/*void as its an init and the vals are stored-bullshit*/{
	return &connection{
		// wait a sec buffioreader should be later as the newreader takes io reader?
		buffioreader: bufio.NewReader(&con.ioreader), // to be init the ioreader somewhere else but
		// this ioreader aint a struct its an interface and so is the below what to do with that
		// initing an interface? what? um what is an interface in go
		//iowriter: io.
	}
}
// now to acces the buffer of uint8_t type and then doing some voodoo
// wait how is it that i removed the types from params and its accepted? and output is just
func (con *connection)connReader(bufio *buffio/*.Reader*/.buf ,
	readandwriteposition *buffio.rd) ([]byte, err){
	//[]byte is just char output very small extract print that writer will...
	// the function which is supposedly be like cpp this keyword and has 2 inputs? like
	// what else the Reader struct have
	for i := 0; i<bufio.NewReaderSize(); i++{
		fm.Printf("will loop to each separate newreadersize? for each con?")
	}

}

func main(){
	// the tcp server using buffio for read and io for write

}
// simple a reader for the buffio and its included struct also the writer io struct included

func handleconn(conn *net.Conn){//ou forgot about the defer its the closing function can be placed anywhere
	// defer promises that when function block execution finishes it is executed
	//defer conn.Close(); wrong should be at main not here its more of init steps
	// the handler for the connections maybe pooling?
	for _, error := conn.Scan (){
		// the parse thingy here ignored the
	}
}
