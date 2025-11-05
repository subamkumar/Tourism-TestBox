package main

import (
	"context"
	"errors"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func main() {
	connection, err := mongo.Connect(context.TODO(), options.Client().ApplyURI("mongodb://localhost:27017"))
	if err != nil {
		panic(errors.New("connection error"))
	}

	col := connection.Database("nomadshout").Collection("blog")

	if col == nil {
		panic(errors.New("database or collection doesn't exists"))
	}

	// Create DataSet
	var BlogDataSet []BlogData
	count := 1
	for i := 1; i < 10; i++ {
		Blog := BlogData{
			Id: string(count),
		}
		BlogDataSet = append(BlogDataSet, Blog)
	}

	//col.InsertMany(context.TODO())
}
