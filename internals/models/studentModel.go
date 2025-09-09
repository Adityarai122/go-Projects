package models
import (	"go.mongodb.org/mongo-driver/bson/primitive")
type Student struct{
	Id   primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Name   string `json:"name"`
	Email  string `json:"email"`
	RollNo int64  `json:"rollNo" `
	UserID string             `bson:"user_id,omitempty" json:"user_id"`
}

type StudentRepository interface {
	Create(student *Student) (*Student,error)
	GetByID(id primitive.ObjectID) (*Student, error)
	GetAll() ([]*Student, error)
	Update(id string,student *Student) (*Student,error)
	Delete(id primitive.ObjectID) (bool,error)
}


// func NewStudent(id int64, name string, email string, rollNo int64)*Student{
// 	return &Student{
// 		Id: id,
// 		Name: name,
// 		Email: email,
// 		RollNo: rollNo,
// 	}
// }

// Ye interface bana do taaki future me DB change ho to bas implementation change karni pade