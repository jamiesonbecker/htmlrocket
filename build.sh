#! /bin/bash

clear

mkdir -p ~/.local/bin/

echo "Starting build loop for htmlrocket in $(pwd) ..."

(
	sleep 1
	echo "Triggering initial build ..."
	touch ./main.go
) &

while true
do
	echo "Waiting for changes to *.go files in $(pwd) ..."
		ls -1 $(pwd)/*go
	inotifywait -e modify -e create -e delete -e move -e attrib $(pwd)/*go
	echo "Building.."
	go build . && sudo cp -Rpv ./htmlrocket /usr/local/bin/
	# go build . && sudo mv -vf ./htmlrocket /usr/local/bin/
done
