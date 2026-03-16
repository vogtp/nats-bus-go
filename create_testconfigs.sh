CMD=./nats-bus-go
CMD="go run ."
$CMD kv testconfig all csv "oim.accounts.>"
$CMD kv testconfig stud json "oim.accounts.stud.>"
$CMD kv testconfig staff json "oim.accounts.staff.>"
$CMD kv testconfig phil2 csv "oim.accounts.*.phil2"