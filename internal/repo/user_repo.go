package repo

import "go.mongodb.org/mongo-driver/v2/mongo"

type UserRepo interface {
}

type userRepo struct {
	coll *mongo.Collection
}

func NewMongoUserRepository(db *mongo.Database) UserRepo {
	userColl := db.Collection("user")
	return &userRepo{
		coll: userColl,
	}
}
