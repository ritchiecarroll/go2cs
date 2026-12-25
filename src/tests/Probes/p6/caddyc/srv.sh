# srv.sh <tag> <exe> <port> : start with a config, talk to the admin interface, stop
mkdir -p $WORK/cadt; cd $WORK/cadt; export HOME=$PWD/h$1 XDG_CONFIG_HOME=$PWD/h$1 XDG_DATA_HOME=$PWD/h$1 DOTNET_ROLL_FORWARD=Major; mkdir -p h$1; P=$3; A=127.0.0.1:$P
printf '{"admin":{"listen":"%s"},"logging":{"logs":{"default":{"level":"DEBUG"}}}}' $A > c$1.json
$2 run --config c$1.json > $1.log 2>&1 & p=$!
for i in $(seq 1 60); do curl -s --noproxy '*' -o /dev/null http://$A/config/ && break; sleep 0.5; done
q() { echo "-- $*" | sed "s/$P/PORT/g"; curl -s --noproxy "*" -i "$@" | grep -v "^Date" | sed "s/$P/PORT/g" | tr -d "\r"; echo; }
{ q http://$A/config/; q http://$A/config/logging/logs/default/level; q -X PATCH -H 'Content-Type: application/json' -d '"INFO"' http://$A/config/logging/logs/default/level
q http://$A/config/logging; q -X POST -H 'Content-Type: application/json' -d '{"x":1}' http://$A/load; q -X POST -d '{bad' -H 'Content-Type: application/json' http://$A/load; q http://$A/nope; q -X DELETE http://$A/config/none/x
q http://$A/pki/ca/local; q -H 'Host: evil.example' http://$A/config/; q -H 'Origin: http://evil.example' http://$A/config/; q -I http://$A/config/; q -X POST http://$A/stop; } > $1.adm 2>&1
sleep 1; kill -0 $p 2>/dev/null && { echo "still running"; kill $p; }; wait $p; echo "exit $?" >> $1.adm
