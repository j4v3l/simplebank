package gapi

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	mockdb "github.com/techschool/simplebank/db/mock"
	db "github.com/techschool/simplebank/db/sqlc"
	"github.com/techschool/simplebank/pb"
	"github.com/techschool/simplebank/util"
	"github.com/techschool/simplebank/val"
	"go.uber.org/mock/gomock"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestLoginInvalidCredentials(t *testing.T) {
	user, _ := randomUser(t, util.DepositorRole)
	store := mockdb.NewMockStore(gomock.NewController(t))
	server := newTestServer(t, store, nil)

	store.EXPECT().GetUser(gomock.Any(), "missing").Return(db.User{}, db.ErrRecordNotFound)
	store.EXPECT().GetUser(gomock.Any(), user.Username).Return(user, nil)

	for _, name := range []string{"missing", user.Username} {
		resp, err := server.LoginUser(t.Context(), &pb.LoginUserRequest{
			Username: name, Password: "wrong-password",
		})
		require.Nil(t, resp)
		require.Equal(t, codes.Unauthenticated, status.Code(err))
		require.Equal(t, "invalid username or password", status.Convert(err).Message())
	}
}

func TestPasswordByteLimit(t *testing.T) {
	require.NoError(t, val.ValidatePassword(strings.Repeat("é", 36)))
	store := mockdb.NewMockStore(gomock.NewController(t))
	server := newTestServer(t, store, nil)
	_, err := server.LoginUser(t.Context(), &pb.LoginUserRequest{
		Username: "tester", Password: strings.Repeat("é", 37),
	})
	require.Equal(t, codes.InvalidArgument, status.Code(err))
}
