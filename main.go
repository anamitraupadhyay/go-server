package main

import (
	"bufio"
	"io"
	"net"
	"fmt"
	"context"
	//"crypto/tls"// tls required for quic implementation
	//"github.com/quic-go/quic-go"
	"google.golang.org/grpc"
)

// mission change as this will act as orchestrator for the c msquic and tha twill be its trigger
// a custom struct for the conn? or maybe idk that has the buffio.reader and io.writer
// maybe separately that is the issue, does grpc for 2 way comms need a client side and server side explicit?
// shit is real and yes its required
type connection struct{
	// this is the connection having buffio io reader writer
	net.Conn//embedded this shit and got all the read write and all other shits hehe
	/* holy shit go
	Use Embedding if you want to pass your struct into functions that expect a net.Conn (like io.Copy or http.Serve).
	Use Named Field if the connection is just one piece of a larger object (like a database handler or a game player object).
	*/
	//buffioreader *buffio.Reader;
	//iowriter *io.Writer;
	// this has the reader writer both - am i sure as the newreader will require the io.reader
	//ioreader *io.Reader
	// maybe for conjunction between piepreader and pipewriter is better as state management, its for background
	// the better is below over than separate upper buffered reader 
	readandwrite bufio.ReadWriter
}

// Write needs Flush - override
func (c *Connection) Write(p []byte) (int, error) {
    n, err := c.ReadWriter.Write(p)
    if err != nil {
        return n, err
    }
    return n, c.ReadWriter.Flush() 
}

// Read DOES NOT need Flush, it just works - override
func (c *Connection) Read(p []byte) (int, error) {
    return c.ReadWriter.Read(p)
}

func NewConnection(con net.Conn) *connection/*void as its an init and the vals are stored-bullshit*/{
	return &connection{
		// wait a sec buffioreader should be later as the newreader takes io reader?
		//buffioreader: bufio.NewReader(&con.ioreader), // to be init the ioreader somewhere else but
		// this ioreader aint a struct its an interface and so is the below what to do with that
		// initing an interface? what? um what is an interface in go
		//iowriter: io.
		Conn : con,
		readandwrite: bufio.NewReadWriter(
			bufio.NewReader(con),
			bufio.NewWriter(con),
		),
	}
}
// now to acces the buffer of uint8_t type and then doing some voodoo
// wait how is it that i removed the types from params and its accepted? and output is just
func (con *connection)connReader(bufio *buffio/*.Reader*/.buf ,
	readandwriteposition *buffio.rd) ([]byte, err){
	//[]byte is just char output very small extract print that writer will...
	// the function which is supposedly be like cpp this keyword and has 2 inputs? like
	// what else the Reader struct have
	for i := 0; i<bufio.ReaderSize(); i++{
		fm.Printf("will loop to each separate newreadersize? for each con?")
	}

}

// trigger through the uds connection or ipc that to be determined
func main(){
	// the tcp server using buffio for read and io for write, by the way not tcp but grpc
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
// maybe got of a wrong foot but i guess this design is wrong and all
// starting the client and server instance from the the net pkg so no bidirectional grpc for now
type struct server{
	// declarations for the server side "listener"
}
type struct client {
	// declarations doe the client side "sender action taker"
}
type struct relayinstance{
	client *CLient
	server *Server
}
func (s *server) serverbuild(void) (server, error){
}
func (c *client) clientBuild(void) (client, error){
}