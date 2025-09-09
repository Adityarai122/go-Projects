package repositories

// models → Student struct aur StudentRepository interface define kiya gaya hai.

// config → MongoDB client aur DB instance access karne ke liye.

// bson → MongoDB ke documents ke liye encoding/decoding (like JSON).

// primitive → BSON types (jaise ObjectID), though abhi tumhare code me use nahi hua.
import (
	"context"
	"fmt"
	"pratice/internals/configdb"
	"pratice/internals/models"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type MongoStudentRepo struct{}

// MongoStudentRepo implements StudentRepository
func NewMongoStudentRepo() models.StudentRepository {
	return &MongoStudentRepo{}
}

func (m *MongoStudentRepo) Create(student *models.Student) (*models.Student, error) {
    collection := configdb.DB.Collection("students")
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    // 1️⃣ Check if email already exists
    var existingStudent models.Student
    err := collection.FindOne(ctx, bson.M{"email": student.Email}).Decode(&existingStudent)
    if err == nil {
        // Student with this email already exists
        return nil, fmt.Errorf("student with email %s already exists", student.Email)
    }
    if err != mongo.ErrNoDocuments {
        // Agar koi aur error aaya
        return nil, err
    }

    // 2️⃣ Insert student
    result, err := collection.InsertOne(ctx, student)
    if err != nil {
        return nil, err
    }

    // 3️⃣ MongoDB generated ID ko client side struct me set karo
    student.Id= result.InsertedID.(primitive.ObjectID)

    return student, nil
}


func (m *MongoStudentRepo) GetByID(id primitive.ObjectID) (*models.Student, error) {
	collection := configdb.DB.Collection("students")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var student models.Student
	filter := bson.M{"_id": id}

	// MongoDB se document find karo
	err := collection.FindOne(ctx, filter).Decode(&student)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			// Agar student exist nahi karta to custom error return karo
			return nil, fmt.Errorf("student  not found")
		}
		// Agar koi aur error aaya to wo return karo
		return nil, err
	}

	// Student found → return student
	return &student, nil
}


func (m *MongoStudentRepo) GetAll() ([]*models.Student, error) {
	collection := configdb.DB.Collection("students")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cursor, err := collection.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var students []*models.Student
	for cursor.Next(ctx) {
		var student models.Student
		if err := cursor.Decode(&student); err != nil {
			return nil, err
		}
		students = append(students, &student)
	}
	return students, nil
}

func (m *MongoStudentRepo) Update(id string, student * models.Student) (*models.Student, error) {
	collection := configdb.DB.Collection("students")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// String id ko ObjectID me convert karna (Mongo _id ke liye)
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, fmt.Errorf("invalid id format: %v", err)
	}

	// Pehle check karo student exist karta hai ya nahi
	var existingStudent models.Student
	err = collection.FindOne(ctx, bson.M{"_id": objID}).Decode(&existingStudent)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("student not found")
		}
		return nil, err
	}

	// Update fields prepare karo (sirf wahi jo aaye hain)
	updateFields := bson.M{}
	if student.Name != "" {
		updateFields["name"] = student.Name
	}
	if student.Email != "" {
		updateFields["email"] = student.Email
	}
	if student.RollNo != 0 {
		updateFields["rollNo"] = student.RollNo
	}

	// Agar kuch bhi update nahi hai to return karo existing student
	if len(updateFields) == 0 {
		return &existingStudent, nil
	}

	update := bson.M{"$set": updateFields}

	// Ab update karo aur updated document return karo
	var updatedStudent models.Student
	err = collection.FindOneAndUpdate(
		ctx,
		bson.M{"_id": objID},
		update,
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&updatedStudent)

	if err != nil {
		return nil, err
	}

	return &updatedStudent, nil
}


func (m *MongoStudentRepo) Delete(id primitive.ObjectID) (bool, error) {
	collection := configdb.DB.Collection("students")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	filter := bson.M{"_id": id}
	result, err := collection.DeleteOne(ctx, filter)
	if err != nil {
		return false, err
	}

	if result.DeletedCount == 0 {
		return false, fmt.Errorf("student with ID %s not found", id.Hex())
	}

	fmt.Printf("Student  successfully deleted")
	return true, nil
}

