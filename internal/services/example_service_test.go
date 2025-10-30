package services

import (
	"fmt"
	"testing"

	"go-vue-monolith/internal/models"
	"go-vue-monolith/internal/testutils"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type ExampleServiceTestSuite struct {
	suite.Suite
	testDB  *testutils.TestDB
	service *ExampleService
	user    *models.User
}

func (suite *ExampleServiceTestSuite) SetupTest() {
	suite.testDB = testutils.SetupTestDB(suite.T())
	suite.service = NewExampleService(suite.testDB.DB)
	suite.user = suite.testDB.CreateTestUser(suite.T(), "test@example.com", "password123")
}

func (suite *ExampleServiceTestSuite) TearDownTest() {
	suite.testDB.TeardownTestDB(suite.T())
}

func (suite *ExampleServiceTestSuite) TestCreateExample() {
	req := &CreateRequest{
		Title:       "Test Example",
		Description: "Test Description",
	}

	example, err := suite.service.Create(suite.user.ID, req)
	assert.NoError(suite.T(), err)
	assert.NotZero(suite.T(), example.ID)
	assert.NotZero(suite.T(), example.CreatedAt)
	assert.Equal(suite.T(), "Test Example", example.Title)
}

func (suite *ExampleServiceTestSuite) TestGetExampleByID() {
	// Create example
	example := suite.testDB.CreateTestExample(suite.T(), suite.user.ID, "Test Example", "Test Description")

	// Get example
	foundExample, err := suite.service.GetByID(example.ID)
	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), foundExample)
	assert.Equal(suite.T(), example.Title, foundExample.Title)
	assert.Equal(suite.T(), example.Description, foundExample.Description)
	assert.Equal(suite.T(), example.UserID, foundExample.UserID)
}

func (suite *ExampleServiceTestSuite) TestGetExampleByIDNotFound() {
	foundExample, err := suite.service.GetByID(999)
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), foundExample)
}

func (suite *ExampleServiceTestSuite) TestGetAllExamples() {
	// Create multiple examples
	suite.testDB.CreateTestExample(suite.T(), suite.user.ID, "Example 1", "Description 1")
	suite.testDB.CreateTestExample(suite.T(), suite.user.ID, "Example 2", "Description 2")
	suite.testDB.CreateTestExample(suite.T(), suite.user.ID, "Example 3", "Description 3")

	// Get all examples with pagination
	examples, total, err := suite.service.GetAll(1, 10)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), examples, 3)
	assert.Equal(suite.T(), int64(3), total)
}

func (suite *ExampleServiceTestSuite) TestGetAllExamplesWithPagination() {
	// Create multiple examples
	for i := 1; i <= 5; i++ {
		suite.testDB.CreateTestExample(suite.T(), suite.user.ID, fmt.Sprintf("Example %d", i), fmt.Sprintf("Description %d", i))
	}

	// Get first page
	examples, total, err := suite.service.GetAll(1, 2)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), examples, 2)
	assert.Equal(suite.T(), int64(5), total)

	// Get second page
	examples, total, err = suite.service.GetAll(2, 2)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), examples, 2)
	assert.Equal(suite.T(), int64(5), total)

	// Get third page
	examples, total, err = suite.service.GetAll(3, 2)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), examples, 1)
	assert.Equal(suite.T(), int64(5), total)
}

func (suite *ExampleServiceTestSuite) TestGetAllExamplesWithSearch() {
	// Create examples with different names
	suite.testDB.CreateTestExample(suite.T(), suite.user.ID, "Apple Example", "Description about apples")
	suite.testDB.CreateTestExample(suite.T(), suite.user.ID, "Banana Example", "Description about bananas")
	suite.testDB.CreateTestExample(suite.T(), suite.user.ID, "Cherry Example", "Description about cherries")

	// Search by title
	examples, total, err := suite.service.Search("apple", 1, 10)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), examples, 1)
	assert.Equal(suite.T(), int64(1), total)
	assert.Contains(suite.T(), examples[0].Title, "Apple")

	// Search by description
	examples, total, err = suite.service.Search("bananas", 1, 10)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), examples, 1)
	assert.Equal(suite.T(), int64(1), total)
	assert.Contains(suite.T(), examples[0].Description, "bananas")
}

func (suite *ExampleServiceTestSuite) TestGetByUserID() {
	// Create another user
	user2 := suite.testDB.CreateTestUser(suite.T(), "user2@example.com", "password123")

	// Create examples for both users
	suite.testDB.CreateTestExample(suite.T(), suite.user.ID, "User1 Example1", "Description 1")
	suite.testDB.CreateTestExample(suite.T(), suite.user.ID, "User1 Example2", "Description 2")
	suite.testDB.CreateTestExample(suite.T(), user2.ID, "User2 Example1", "Description 3")

	// Get examples for user 1
	examples, total, err := suite.service.GetByUserID(suite.user.ID, 1, 10)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), examples, 2)
	assert.Equal(suite.T(), int64(2), total)

	// Get examples for user 2
	examples, total, err = suite.service.GetByUserID(user2.ID, 1, 10)
	assert.NoError(suite.T(), err)
	assert.Len(suite.T(), examples, 1)
	assert.Equal(suite.T(), int64(1), total)
}

func (suite *ExampleServiceTestSuite) TestUpdateExample() {
	// Create example
	example := suite.testDB.CreateTestExample(suite.T(), suite.user.ID, "Original Name", "Original Description")

	// Update example
	updatedTitle := "Updated Name"
	updatedDescription := "Updated Description"
	updateReq := &UpdateRequest{
		Title:       &updatedTitle,
		Description: &updatedDescription,
	}
	
	updatedExample, err := suite.service.Update(example.ID, suite.user.ID, updateReq)
	assert.NoError(suite.T(), err)

	// Verify update
	assert.Equal(suite.T(), "Updated Name", updatedExample.Title)
	assert.Equal(suite.T(), "Updated Description", updatedExample.Description)
}

func (suite *ExampleServiceTestSuite) TestDeleteExample() {
	// Create example
	example := suite.testDB.CreateTestExample(suite.T(), suite.user.ID, "Test Example", "Test Description")

	// Delete example
	err := suite.service.Delete(example.ID, suite.user.ID)
	assert.NoError(suite.T(), err)

	// Verify deletion
	foundExample, err := suite.service.GetByID(example.ID)
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), foundExample)
}

func (suite *ExampleServiceTestSuite) TestDeleteNonExistentExample() {
	err := suite.service.Delete(999, suite.user.ID)
	assert.Error(suite.T(), err)
}

func TestExampleServiceTestSuite(t *testing.T) {
	suite.Run(t, new(ExampleServiceTestSuite))
}