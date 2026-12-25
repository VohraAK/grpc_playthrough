package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"time"

	pb "github.com/VohraAK/grpc_playthrough/library_proto"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// server instance which embeds the gRPC server struct
type server struct {
	pb.UnimplementedLibraryServer

	// store app attrs, functionalities here
	books    map[int64]*pb.Book
	borrowed map[int64]bool
}

// rpc definitions
func (s *server) GetCatalogue(catReq *pb.CatalogueRequest, stream grpc.ServerStreamingServer[pb.Catalogue]) error {
	log.Printf("GetCatalogue request: %v", catReq.String())

	books := []*pb.Book{
		&pb.Book{
			Isbn:   1,
			Author: "Franz Kafka",
			Name:   "The Metamorphosis",
		},
		&pb.Book{
			Isbn:   5,
			Author: "George Orwell",
			Name:   "1984",
		},
		&pb.Book{
			Isbn:   9,
			Author: "Steve Coll",
			Name:   "Ghost Wars",
		},
	}

	// sending one book at a time
	for i, _ := range books {
		stream.Send(&pb.Catalogue{
			Books: []*pb.Book{books[i]},
		})
	}

	return nil
}

func (s *server) BorrowBook(ctx context.Context, bookReq *pb.BookRequest) (*pb.BorrowBookResponse, error) {
	log.Printf("BorrowBook request: %v", bookReq)

	_, ok := s.books[bookReq.Isbn]
	if !ok {
		return nil, fmt.Errorf("book not found! isbn: %d", bookReq.Isbn)
	}

	if s.borrowed[bookReq.Isbn] {
		return nil, fmt.Errorf("book already borrowed! isbn: %d", bookReq.Isbn)
	}

	// s.borrowed[bookReq.Isbn] = true

	return &pb.BorrowBookResponse{
		Book:      s.books[bookReq.Isbn],
		IssueDate: timestamppb.New(time.Now()),
		DueDate:   timestamppb.New(time.Now().AddDate(0, 0, 14)),
	}, nil
}

func (s *server) GetBookStatus(ctx context.Context, bookReq *pb.BookRequest) (*pb.BookStatusResponse, error) {
	log.Printf("GetBookStatus request: %v", bookReq.String())

	// checks if the book is available for borrowing
	_, ok := s.books[bookReq.Isbn]
	if !ok {
		return nil, fmt.Errorf("book not available! isbn: %d", bookReq.Isbn)
	}

	return &pb.BookStatusResponse{
		Isbn:      bookReq.Isbn,
		Available: !s.borrowed[bookReq.Isbn],
	}, nil
}

func main() {
	books := []*pb.Book{
		{Isbn: 1, Author: "Franz Kafka", Name: "The Metamorphosis"},
		{Isbn: 5, Author: "George Orwell", Name: "1984"},
		{Isbn: 9, Author: "Steve Coll", Name: "Ghost Wars"},
	}

	s := &server{
		books:    make(map[int64]*pb.Book),
		borrowed: make(map[int64]bool),
	}
	for _, book := range books {
		s.books[book.Isbn] = book
	}

	lis, err := net.Listen("tcp", ":6969")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterLibraryServer(grpcServer, s)

	fmt.Println("server is up!")

	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}

}
