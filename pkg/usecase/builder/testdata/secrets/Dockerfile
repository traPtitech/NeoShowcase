FROM alpine:3.22
RUN --mount=type=secret,id=BUILD_SECRET,env=BUILD_SECRET,required=true test "$(printf %s "$BUILD_SECRET" | base64)" = "dGVzdC1zZWNyZXQtdmFsdWU="
