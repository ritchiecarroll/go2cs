package convertedtestharness

// Pinger is satisfied by *pinger, but this production half never converts a *pinger to it: only the
// white-box test does (friend_test.go), the shape go-sql-driver/mysql's driver_test.go asserts with
// `_ driver.Pinger = &mysqlConn{}`. The pointer adapter is therefore generated into the TEST assembly.
type Pinger interface {
	Ping() int
}

// pinger is unexported, so its methods are internal in C#. Ping records its receiver, which lets the
// receiver escape: go2cs emits it in the direct-ж form (`Ping(this ж<pinger>)`), the form a test
// assembly's adapter can only reach through production's InternalsVisibleTo grant.
type pinger struct {
	count int
}

var lastPinger *pinger

func (p *pinger) Ping() int {
	lastPinger = p
	p.count++

	return p.count
}
