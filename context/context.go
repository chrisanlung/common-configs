package context

import (
	"context"
	"encoding/base64"
	"fmt"
	"strings"

	"github.com/yourorg/common-configs/constant/str"
	"github.com/yourorg/common-configs/constant/sym"
	"github.com/yourorg/common-configs/log"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc/metadata"
)

const (
	traceparentFormat  = "00-%s-%s-01"
	tokenKey           = "token"
	userIdKey          = "userId"
	usernameKey        = "username"
	fullnameKey        = "fullname"
	realmKey           = "realm"
	emailKey           = "email"
	rolesKey           = "roles"
	terminalIdKey      = "terminalId"
	providerIdKey      = "providerId"
	policyGroupIdKey   = "policyGroupId"
	policyGroupNameKey = "policyGroupName"
	partnerTypeKey     = "partnerType"
	partnerIdKey       = "partnerId"
)

var (
	keys = []string{tokenKey, userIdKey, usernameKey, fullnameKey, realmKey, emailKey, terminalIdKey, providerIdKey}
)

func GetAllManagedKey() []string {
	return keys
}

func AddManagedKey(key string) {
	keys = append(keys, key)
}

func NewContextFromTraceParent(ctx context.Context) context.Context {
	return ContextWithTraceParent(context.Background(), TraceParentFromContext(ctx))
}

func NewContextWithProviderData(ctx context.Context) context.Context {
	nCtx := NewContextFromTraceParent(ctx)

	// extract
	realm, _ := RealmFromContext(ctx)
	terminalId, _ := TerminalIdFromContext(ctx)
	providerId, _ := ProviderIdFromContext(ctx)
	userId, _ := UserIdFromContext(ctx)
	userName, _ := UsernameFromContext(ctx)
	fullName, _ := FullNameFromContext(ctx)
	roles, _ := RolesFromContext(ctx)

	// reassign
	nCtx = ContextWithRealm(nCtx, realm)
	nCtx = ContextWithTerminalId(nCtx, terminalId)
	nCtx = ContextWithProviderId(nCtx, providerId)
	nCtx = ContextWithUserId(nCtx, userId)
	nCtx = ContextWithUsername(nCtx, userName)
	nCtx = ContextWithFullName(nCtx, fullName)
	nCtx = ContextWithRoles(nCtx, roles)

	return nCtx
}

func TraceParentFromContext(ctx context.Context) string {
	sc := trace.SpanContextFromContext(ctx)
	return fmt.Sprintf(traceparentFormat, sc.TraceID().String(), sc.SpanID().String())
}

func ContextWithTraceParent(parent context.Context, traceparent string) context.Context {
	traceId := trace.TraceID{}
	spanId := trace.SpanID{}
	if traceparent != str.Empty {
		var err error
		s := strings.Split(traceparent, sym.Hyphen)
		traceId, err = trace.TraceIDFromHex(s[1])
		if err != nil {
			log.Warnf(parent, "Failed to get trace ID from traceparent, traceparent=%s, error=%v", traceparent, err)
		}
		spanId, err = trace.SpanIDFromHex(s[2])
		if err != nil {
			log.Warnf(parent, "Failed to get span ID from traceparent, traceparent=%s, error=%v", traceparent, err)
		}
	}

	sc := trace.NewSpanContext(trace.SpanContextConfig{
		TraceID: traceId,
		SpanID:  spanId,
	})

	return trace.ContextWithSpanContext(parent, sc)
}

func TraceIdFromContext(ctx context.Context) string {
	sc := trace.SpanContextFromContext(ctx)
	return sc.TraceID().String()
}

func SpanIdFromContext(ctx context.Context) string {
	sc := trace.SpanContextFromContext(ctx)
	return sc.SpanID().String()
}

func ContextWithToken(parentContext context.Context, token string) context.Context {
	return context.WithValue(
		parentContext,
		tokenKey,
		token,
	)
}

func TokenFromContext(ctx context.Context) (token string, exists bool) {
	if ctx.Value(tokenKey) == nil {
		return str.Empty, false
	}
	token, ok := ctx.Value(tokenKey).(string)
	return token, ok
}

func ContextWithUserId(parentContext context.Context, userId string) context.Context {
	return context.WithValue(parentContext, userIdKey, userId)
}

func UserIdFromContext(ctx context.Context) (userId string, exists bool) {
	if ctx.Value(userIdKey) == nil {
		return str.Empty, false
	}
	return ctx.Value(userIdKey).(string), true //nolint:errcheck
}

func ContextWithUsername(parentContext context.Context, username string) context.Context {
	return context.WithValue(parentContext, usernameKey, username)
}

func UsernameFromContext(ctx context.Context) (username string, exists bool) {
	if ctx.Value(usernameKey) == nil {
		return str.Empty, false
	}
	return ctx.Value(usernameKey).(string), true //nolint:errcheck
}

func ContextWithFullName(parentContext context.Context, fullname string) context.Context {
	return context.WithValue(parentContext, fullnameKey, fullname)
}

func FullNameFromContext(ctx context.Context) (fullname string, exists bool) {
	if ctx.Value(fullnameKey) == nil {
		return str.Empty, false
	}
	return ctx.Value(fullnameKey).(string), true //nolint:errcheck
}

func ContextWithRealm(parentContext context.Context, realm string) context.Context {
	return context.WithValue(parentContext, realmKey, realm)
}

func RealmFromContext(ctx context.Context) (realm string, exists bool) {
	if ctx.Value(realmKey) == nil {
		return str.Empty, false
	}
	return ctx.Value(realmKey).(string), true //nolint:errcheck
}

func ContextWithEmail(parentContext context.Context, email string) context.Context {
	return context.WithValue(parentContext, emailKey, email)
}

func EmailFromContext(ctx context.Context) (roles string, exists bool) {
	if ctx.Value(emailKey) == nil {
		return str.Empty, false
	}
	return ctx.Value(emailKey).(string), true //nolint:errcheck
}

func RolesFromContext(ctx context.Context) (roles []string, exists bool) {
	if ctx.Value(rolesKey) == nil {
		return nil, false
	}
	roles, ok := ctx.Value(rolesKey).([]string)
	return roles, ok
}

func ContextWithRoles(parentContext context.Context, roles []string) context.Context {
	return context.WithValue(parentContext, rolesKey, roles)
}

func ContextWithTerminalId(parentContext context.Context, terminalId string) context.Context {
	return context.WithValue(parentContext, terminalIdKey, terminalId)
}

func ContextWithPolicyGroupId(parentContext context.Context, policyGroupId string) context.Context {
	return context.WithValue(parentContext, policyGroupIdKey, policyGroupId)
}

func ContextWithPolicyGroupName(parentContext context.Context, policyGroupName string) context.Context {
	return context.WithValue(parentContext, policyGroupNameKey, policyGroupName)
}

func ContextWithPartnerType(parentContext context.Context, partnerType string) context.Context {
	return context.WithValue(parentContext, partnerTypeKey, partnerType)
}

func ContextWithPartnerId(parentContext context.Context, partnerId string) context.Context {
	return context.WithValue(parentContext, partnerIdKey, partnerId)
}

func PartnerTypeFromContext(ctx context.Context) (partnerType string, exists bool) {
	if ctx.Value(partnerTypeKey) == nil {
		return str.Empty, false
	}
	partnerType, ok := ctx.Value(partnerTypeKey).(string)
	return partnerType, ok
}

func PartnerIdFromContext(ctx context.Context) (partnerId string, exists bool) {
	if ctx.Value(partnerIdKey) == nil {
		return str.Empty, false
	}
	partnerId, ok := ctx.Value(partnerIdKey).(string)
	return partnerId, ok
}

func TerminalIdFromContext(ctx context.Context) (terminalId string, exists bool) {
	if ctx.Value(terminalIdKey) == nil {
		return str.Empty, false
	}
	terminalId, ok := ctx.Value(terminalIdKey).(string)
	return terminalId, ok
}

func ContextWithProviderId(parentContext context.Context, providerId string) context.Context {
	return context.WithValue(parentContext, providerIdKey, providerId)
}

func ProviderIdFromContext(ctx context.Context) (terminalId string, exists bool) {
	if ctx.Value(providerIdKey) == nil {
		return str.Empty, false
	}
	providerId, ok := ctx.Value(providerIdKey).(string)
	return providerId, ok
}

func PolicyGroupIdFromContext(ctx context.Context) (string, bool) {
	if ctx.Value(policyGroupIdKey) == nil {
		return str.Empty, false
	}
	policyGroupId, ok := ctx.Value(policyGroupIdKey).(string)
	return policyGroupId, ok
}

func PolicyGroupNameFromContext(ctx context.Context) (string, bool) {
	if ctx.Value(policyGroupNameKey) == nil {
		return str.Empty, false
	}
	policyGroupName, ok := ctx.Value(policyGroupNameKey).(string)
	return policyGroupName, ok
}

func MetadataContextFromIncomingContext(ctx context.Context) context.Context {
	md, exists := metadata.FromIncomingContext(ctx)
	if exists {
		for _, key := range GetAllManagedKey() {
			values := md.Get(key)
			if len(values) > 0 && values[0] != str.Empty {
				value := values[0]
				valueBytes, err := base64.StdEncoding.DecodeString(value)
				if err != nil {
					log.Errorf(ctx, err, "error on decode base64 GRPC metadata value, key=%s, value=%s", key, value)
					continue
				}
				ctx = context.WithValue(
					ctx,
					key,
					string(valueBytes),
				)
			}
		}
	}
	return ctx
}

func MetadataContextToOutgoingContext(ctx context.Context) context.Context {
	m := make(map[string]string)
	for _, key := range GetAllManagedKey() {
		if ctx.Value(key) != nil {
			value, _ := ctx.Value(key).(string) //nolint:errcheck // Type assertion failure is handled by blank identifier
			m[key] = base64.StdEncoding.EncodeToString([]byte(value))
		}
	}
	md := metadata.New(m)
	return metadata.NewOutgoingContext(ctx, md)
}
