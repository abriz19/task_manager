// data/task_service.go
package data

import (
	"context"
	"errors"
	"os"
	"task_manager/models"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var (
	client   *mongo.Client
	taskColl *mongo.Collection
	ctx      = context.TODO()
)

func ConnectDB(uri string) error {
	clientOptions := options.Client().ApplyURI(uri)
	c, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return err
	}

	err = c.Ping(ctx, nil)
	if err != nil {
		return err
	}

	client = c
	taskColl = client.Database(os.Getenv("DB_NAME")).Collection("tasks")
	return nil
}

func DisconnectDB() {
	if client != nil {
		client.Disconnect(ctx)
	}
}

func GetAllTasks() ([]models.Task, error) {
	var tasks []models.Task
	cursor, err := taskColl.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	if err = cursor.All(ctx, &tasks); err != nil {
		return nil, err
	}
	return tasks, nil
}

func GetTaskByID(id string) (models.Task, error) {
	var task models.Task
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return task, errors.New("invalid id format")
	}

	err = taskColl.FindOne(ctx, bson.M{"_id": objID}).Decode(&task)
	if err == mongo.ErrNoDocuments {
		return task, errors.New("task not found")
	}
	if err != nil {
		return task, err
	}
	return task, nil
}

func CreateTask(title, description, dueDate, status string) (models.Task, error) {
	if title == "" {
		return models.Task{}, errors.New("title is required")
	}
	// set default status if not provided
	if status == "" {
		status = "pending"
	}

	task := models.Task{
		ID:          primitive.NewObjectID(),
		Title:       title,
		Description: description,
		DueDate:     dueDate,
		Status:      status,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	_, err := taskColl.InsertOne(ctx, task)
	if err != nil {
		return models.Task{}, err
	}
	return task, nil
}

func UpdateTask(id string, updates bson.M) (models.Task, error) {
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return models.Task{}, errors.New("invalid id format")
	}

	updates["updated_at"] = time.Now()

	result := taskColl.FindOneAndUpdate(
		ctx,
		bson.M{"_id": objID},
		bson.M{"$set": updates},
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	)

	var updatedTask models.Task
	if err := result.Decode(&updatedTask); err != nil {
		if err == mongo.ErrNoDocuments {
			return updatedTask, errors.New("task not found")
		}
		return updatedTask, err
	}
	return updatedTask, nil
}

func DeleteTask(id string) error {
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return errors.New("invalid id format")
	}

	result, err := taskColl.DeleteOne(ctx, bson.M{"_id": objID})
	if err != nil {
		return err
	}
	if result.DeletedCount == 0 {
		return errors.New("task not found")
	}
	return nil
}