package constants

const (
	// 400_xxx
	ErrorCode_BadRequest_CouldNotBindMultipartForm = 400_001
	ErrorCode_BadRequest_InvalidRequest            = 400_002
	// Not 401: clients treat 401 as an expired session and would sign the user out.
	ErrorCode_BadRequest_WrongCurrentPassword = 400_003
	ErrorCode_BadRequest_SamePassword         = 400_004

	// 401_xxx
	ErrorCode_Unauthorized_InvalidAuthHeader = 401_001
	ErrorCode_Unauthorized_InvalidJWT        = 401_002
	ErrorCode_Unauthorized_MalformedJWT      = 401_003
	ErrorCode_Unauthorized_WrongCredentials  = 401_004

	// 404_xxx
	ErrorCode_NotFound_UserNotFound = 404_001

	// 500_xxx
	ErrorCode_InternalError_DatabaseError               = 500_001
	ErrorCode_InternalError_CouldNotMakeJWTSignedString = 500_002
)
