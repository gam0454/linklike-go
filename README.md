# linklike-go

Spring Boot(Java 21) 서버를 Go 1.22로 포팅한 버전입니다. 외부 의존성은 SQLite 드라이버(`modernc.org/sqlite`, cgo 불필요) 하나뿐입니다.

## 실행

```bash
go mod tidy                      # modernc.org/sqlite 를 go.mod/go.sum 에 추가 (네트워크 필요)
gofmt -w .                       # 생성된 코드의 정렬 정리
go vet ./... && go test ./...
.\run.cmd                        # bin\server.exe 로 빌드 후 실행 (go run . 과 같지만 exe 경로 고정). 기본 :8080, ./masterdata/ 와 ./serverdata.db 를 읽고 ./userdata.db 에 저장
```

옵션: `-addr :8080`, `-masterdata ./masterdata/`, `-serverdata serverdata.db`,
`-userdata userdata.db`(또는 `USERDATA`) — 유저 데이터 SQLite 파일(없으면 생성),
`-dump=false`(또는 `DUMP_RESPONSE=0`) — 매 응답을 `request.txt`에 덤프하는 디버그 기능 끄기.
