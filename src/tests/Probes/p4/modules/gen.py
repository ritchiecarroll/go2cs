import os
head='package main\n\nimport (\n'
P={}
P['gorm']=('gorm.io/gorm@v1.31.2', ['"fmt"','"gorm.io/gorm"','"gorm.io/gorm/utils/tests"'], '''
type User struct {
	ID   uint
	Name string
}

func main() {
	db, err := gorm.Open(tests.DummyDialector{}, &gorm.Config{DryRun: true})
	fmt.Println("RESULT open", err)
	s := db.Where("name = ?", "a").Order("id").Limit(2).Find(&[]User{}).Statement
	fmt.Println("RESULT", s.SQL.String(), s.Vars)
	c := db.Create(&User{Name: "b"}).Statement
	fmt.Println("RESULT", c.SQL.String(), c.Vars)
}
''')
P['postgres']=('gorm.io/driver/postgres@v1.6.2', ['"fmt"','"gorm.io/driver/postgres"','"gorm.io/gorm"'], '''
type User struct {
	ID   uint
	Name string
}

func main() {
	db, err := gorm.Open(postgres.New(postgres.Config{DSN: "port=1 user=u dbname=d"}),
		&gorm.Config{DryRun: true, DisableAutomaticPing: true})
	fmt.Println("RESULT open", err)
	s := db.Where("name = ?", "a").Limit(2).Find(&[]User{}).Statement
	fmt.Println("RESULT", s.SQL.String(), s.Vars)
	c := db.Create(&User{Name: "b"}).Statement
	fmt.Println("RESULT", c.SQL.String(), c.Vars)
}
''')
P['mysql']=('gorm.io/driver/mysql@v1.6.0', ['"fmt"','"gorm.io/driver/mysql"','"gorm.io/gorm"'], '''
type User struct {
	ID   uint
	Name string
}

func main() {
	db, err := gorm.Open(mysql.New(mysql.Config{DSN: "u:p@tcp(127.0.0.1:1)/d", SkipInitializeWithVersion: true}),
		&gorm.Config{DryRun: true, DisableAutomaticPing: true})
	fmt.Println("RESULT open", err)
	s := db.Where("name = ?", "a").Limit(2).Find(&[]User{}).Statement
	fmt.Println("RESULT", s.SQL.String(), s.Vars)
}
''')
P['bubbletea']=('github.com/charmbracelet/bubbletea@v1.3.10', ['"fmt"','"io"','tea "github.com/charmbracelet/bubbletea"'], '''
type model struct{ n int }

type tick struct{}

func next() tea.Msg { return tick{} }

func (m model) Init() tea.Cmd { return next }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if _, ok := msg.(tick); ok {
		m.n++
		if m.n == 3 {
			return m, tea.Quit
		}
		return m, next
	}
	return m, nil
}

func (m model) View() string { return fmt.Sprint("n=", m.n) }

func main() {
	p := tea.NewProgram(model{}, tea.WithInput(nil), tea.WithOutput(io.Discard))
	final, err := p.Run()
	fmt.Println("RESULT", final.View(), err)
}
''')
P['lipgloss']=('github.com/charmbracelet/lipgloss@v1.1.0', ['"fmt"','"github.com/charmbracelet/lipgloss"'], '''
func main() {
	s := lipgloss.NewStyle().Width(14).Padding(0, 1).Border(lipgloss.RoundedBorder()).Align(lipgloss.Center)
	out := s.Render("hello wide world")
	fmt.Println("RESULT", lipgloss.Width(out), lipgloss.Height(out))
	for _, line := range []rune(out) {
		fmt.Print(string(line))
	}
	fmt.Println()
	j := lipgloss.JoinHorizontal(lipgloss.Top, "a\\nbb", " | ", "ccc")
	fmt.Printf("RESULT %q\\n", j)
}
''')
P['golangset']=('github.com/deckarep/golang-set/v2@latest', ['"fmt"','"slices"','mapset "github.com/deckarep/golang-set/v2"'], '''
func main() {
	a := mapset.NewSet(1, 2, 3)
	b := mapset.NewSet(3, 4)
	u := a.Union(b).ToSlice()
	slices.Sort(u)
	fmt.Println("RESULT", u, a.Intersect(b).Cardinality(), a.Contains(2), a.Equal(b))
	n := 0
	for v := range a.Iter() {
		n += v
	}
	fmt.Println("RESULT", n)
}
''')
P['awsconfig']=('github.com/aws/aws-sdk-go-v2/config@v1.33.1', ['"context"','"fmt"','"github.com/aws/aws-sdk-go-v2/config"'], '''
func main() {
	cfg, err := config.LoadDefaultConfig(context.Background(), config.WithRegion("eu-west-1"),
		config.WithSharedConfigFiles([]string{}), config.WithSharedCredentialsFiles([]string{}))
	fmt.Println("RESULT", cfg.Region, err, cfg.RetryMaxAttempts)
}
''')
P['tablewriter']=('github.com/olekukonko/tablewriter@v1.1.4', ['"bytes"','"fmt"','"github.com/olekukonko/tablewriter"'], '''
func main() {
	var b bytes.Buffer
	t := tablewriter.NewTable(&b)
	t.Header("Name", "Qty")
	t.Append([]string{"apple", "3"})
	t.Append([]string{"banana", "12"})
	err := t.Render()
	fmt.Println("RESULT", err)
	fmt.Print(b.String())
}
''')
P['swag']=('github.com/swaggo/swag@v1.16.6', ['"fmt"','"github.com/swaggo/swag"'], '''
type spec struct{}

func (spec) ReadDoc() string { return "{\\"swagger\\":\\"2.0\\"}" }

func main() {
	swag.Register("s", spec{})
	d, err := swag.ReadDoc("s")
	fmt.Println("RESULT", d, err)
	p := swag.New()
	fmt.Println("RESULT", p.GetSwagger().Swagger)
}
''')
P['bun']=('github.com/uptrace/bun@latest', ['"context"','"database/sql"','"database/sql/driver"','"errors"','"fmt"','"github.com/uptrace/bun"','"github.com/uptrace/bun/dialect/sqlitedialect"','"github.com/uptrace/bun/migrate"'], '''
type none struct{}

func (none) Connect(context.Context) (driver.Conn, error) { return nil, errors.New("no db") }
func (none) Driver() driver.Driver                        { return nil }

type User struct {
	ID   int64 `bun:",pk,autoincrement"`
	Name string
}

func main() {
	db := bun.NewDB(sql.OpenDB(none{}), sqlitedialect.New())
	fmt.Println("RESULT", db.NewSelect().Model((*User)(nil)).Where("name = ?", "a").Limit(2).String())
	fmt.Println("RESULT", db.NewInsert().Model(&User{Name: "b"}).String())
	m := migrate.NewMigrations()
	fmt.Println("RESULT", len(m.Sorted()))
}
''')
for name,pkg,desc in (('ginkgov1','github.com/onsi/ginkgo@v1.16.5','github.com/onsi/ginkgo'),('ginkgov2','github.com/onsi/ginkgo/v2@v2.32.1','github.com/onsi/ginkgo/v2')):
    P[name]=(pkg, ['"fmt"','ginkgo "%s"'%desc], '''
type t struct{}

func (t) Fail() {}

var seen []string

var _ = ginkgo.Describe("sum", func() {
	var n int
	ginkgo.BeforeEach(func() { n = 1 })
	ginkgo.It("adds", func() { n++; seen = append(seen, fmt.Sprint("adds ", n)) })
	ginkgo.It("doubles", func() { n *= 4; seen = append(seen, fmt.Sprint("doubles ", n)) })
})

func main() {
	ok := ginkgo.RunSpecs(t{}, "suite")
	fmt.Println("RESULT", ok, len(seen))
	a, b := 0, 0
	for _, s := range seen {
		if s == "adds 2" {
			a++
		}
		if s == "doubles 4" {
			b++
		}
	}
	fmt.Println("RESULT", a, b)
}
''')
for name,(pkg,imps,body) in P.items():
    os.makedirs(name,exist_ok=True)
    open(name+'/main.go','w').write('package main\n\nimport (\n'+''.join('\t'+i+'\n' for i in imps)+')\n'+body)
    open(name+'/pkg','w').write(pkg+'\n')
