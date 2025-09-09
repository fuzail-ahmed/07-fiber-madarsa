package handler

// Define input structure
// The LoginInput struct defines the structure for input data required for user login.
// @property {string} Identity - The `Identity` property in the `LoginInput` struct represents the
// username or identifier that a user provides during the login process. It is tagged with
// `json:"identity"` to specify how this field should be marshaled to and unmarshaled from JSON data.
// @property {string} Password - The `LoginInput` struct represents the input data for a login
// operation. It has two fields:
type LoginInput struct {
	Identity string `json:"identity"`
	Password string `json:"password"`
}

// Define user data structure
// The UserData struct defines the structure of user data with fields for ID, username, email,
// password, and name.
// @property {uint} ID - The `ID` field in the `UserData` struct represents the unique identifier for
// each user in the system. It is of type `uint` and is tagged with `json:"id"` for JSON marshaling
// purposes.
// @property {string} Username - The `UserData` struct defines a data structure with the following
// properties:
// @property {string} Email - The `UserData` struct represents a user data structure with the following
// properties:
// @property {string} Password - The `Password` property in the `UserData` struct represents the
// password of a user. It is a string type field used to store the user's password securely.
// @property {string} Name - The properties in the `UserData` struct are as follows:
type UserData struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Name     string `json:"name"`
}

// The ForgotPasswordInput type in Go represents the input data structure for a forgot password
// request, containing an email field.
// @property {string} Email - The `ForgotPasswordInput` struct has one property:
type ForgotPasswordInput struct {
	Email string `json:"email"`
}

// The `ResetPasswordInput` struct defines the structure for parsing input related to resetting a
// password, including a token and a new password.
// @property {string} Token - The `Token` property in the `ResetPasswordInput` struct is used to store
// the token value that is required for resetting a password.
// @property {string} Password - The `Password` property in the `ResetPasswordInput` struct is used to
// store the new password that the user wants to set when resetting their password.
// Parse input from request body or query parameters
type ResetPasswordInput struct {
	Token    string `json:"token"`
	Password string `json:"password"`
}

// The UpdatePasswordInput struct defines the structure for parsing input related to updating a
// password from a request body in Go.
// @property {string} CurrentPassword - The `UpdatePasswordInput` struct defines the structure for
// parsing input from a request body in a Go program. It contains three fields:
// @property {string} NewPassword - The `NewPassword` property in the `UpdatePasswordInput` struct
// represents the new password that the user wants to update to. It is a string type field and is
// tagged with `json:"new_password"` for JSON marshaling and unmarshaling purposes.
// @property {string} ConfirmPassword - The `ConfirmPassword` property in the `UpdatePasswordInput`
// struct is used to store the user's input for confirming the new password they want to set. This
// field is typically used to ensure that the user has entered the new password correctly by requiring
// them to re-enter it for verification purposes.
type UpdatePasswordInput struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
	ConfirmPassword string `json:"conf_new_password"`
}
