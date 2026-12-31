package errors

import "connectrpc.com/connect"

var (
	ErrAccountOwnership  = New(connect.CodeFailedPrecondition, 9101, "ACCOUNT_OWNERSHIP_PENDING")
	ErrSafetyLimit       = New(connect.CodeResourceExhausted, 9102, "SAFETY_LIMIT")
	ErrGrantDenied       = New(connect.CodePermissionDenied, 9103, "AGENT_GRANT_DENIED")
	ErrAttachmentConsent = New(connect.CodeFailedPrecondition, 9104, "ATTACHMENT_CONSENT_REQUIRED")
)
