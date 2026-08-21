package middleware

import (
	"net/http"
	"strings"

	"QueueLess/internals/utils"
)

func Auth(secertkey string) func(http.Handler) http.Handler {

	return func(next http.Handler) http.Handler{
		return http.HandlerFunc( func(w http.ResponseWriter, r *http.Request) {

			authheader:=r.Header.Get("Authorization")

			if authheader == "" {
				http.Error(w,"missing authorization header",http.StatusUnauthorized)
				return
			}

			tokenstring:=strings.TrimPrefix(authheader,"Bearer ")
			_,err:=utils.ValidateJWT(tokenstring,secertkey)
			if err != nil {
				http.Error(w, "invalid token", http.StatusUnauthorized)
				return
			}

			next.ServeHTTP(w,r)
		})
	}
}