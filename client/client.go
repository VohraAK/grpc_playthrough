package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"time"

	pb "github.com/VohraAK/grpc_playthrough/library_proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	conn, err := grpc.NewClient("localhost:6969", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("could not create client!")
	}
	defer conn.Close()

	// client stub for performing RPCs
	client := pb.NewLibraryClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	// get catalogue
	fmt.Println("getting catalogue...")
	stream, err := client.GetCatalogue(ctx, &pb.CatalogueRequest{})
	if err != nil {
		log.Fatalf("could not get catalogue! %v", err.Error())
	}

	var catalogue []*pb.Book

	for {
		c, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Fatalf("receive: %v", err.Error())
		}
		catalogue = append(catalogue, c.GetBooks()...)
	}

	for _, book := range catalogue {
		fmt.Printf("ISBN %d: %v by %v\n", book.GetIsbn(), book.GetName(), book.GetAuthor())
	}

	var n = len(catalogue)
	lastBook := catalogue[n-1]
	lastBookReq := &pb.BookRequest{Isbn: lastBook.GetIsbn()}

	// get availability of last book in catalogue
	fmt.Printf("checking if [%v by %v] is available... ", lastBook.GetName(), lastBook.GetAuthor())
	statRes, statErr := client.GetBookStatus(ctx, lastBookReq)
	if statErr != nil {
		log.Fatalf("could not get book status! %v", err)
	}

	// if its available, issue it
	if statRes.Available {
		fmt.Println("borrowing book...")
		borrowRes, borrowErr := client.BorrowBook(ctx, lastBookReq)
		if borrowErr != nil {
			log.Fatalf("could not borrow book! %v", borrowErr.Error())
		}

		fmt.Printf("[%v by %v] borrowed until %v\n", lastBook.GetName(), lastBook.GetAuthor(), borrowRes.GetDueDate().AsTime().Local().Format("02/01/2006"))
	}
}
