tests:
	go test -v --count=1 ./...

git-hook:
	cp etc/pre-commit .git/hooks/pre-commit
	chmod +x .git/hooks/pre-commit

database-start:
	bash bin/database/start.sh

database-stop:
	bash bin/database/stop.sh