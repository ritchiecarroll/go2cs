package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/big"
	"strings"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
	"github.com/docker/go-units"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/params"
	"github.com/ethereum/go-ethereum/rlp"
	"github.com/holiman/uint256"
)

type rec struct {
	A uint64
	B []byte
	C []string
	D *big.Int
}

func main() {
	key, err := crypto.HexToECDSA("fad9c8855b740a0b7ed4c221dbad0f33a83a49cad6b3fe8d5817ac83d38b6a19")
	fmt.Println(err)
	addr := crypto.PubkeyToAddress(key.PublicKey)
	fmt.Println(addr.Hex(), addr.Big().BitLen())
	fmt.Println(hexutil.Encode(crypto.Keccak256([]byte("hello"))))
	b, err := rlp.EncodeToBytes(&rec{1024, []byte("dog"), []string{"a", "bc"}, big.NewInt(1 << 40)})
	fmt.Printf("%x %v\n", b, err)
	var r rec
	fmt.Println(rlp.DecodeBytes(b, &r), r.A, string(r.B), r.C, r.D)
	to := common.HexToAddress("0x00000000000000000000000000000000000000aa")
	tx := types.NewTx(&types.LegacyTx{Nonce: 3, To: &to, Value: big.NewInt(params.Ether), Gas: 21000, GasPrice: big.NewInt(params.GWei)})
	signer := types.LatestSignerForChainID(big.NewInt(1))
	fmt.Println(signer.Hash(tx).Hex())
	stx, err := types.SignTx(tx, signer, key)
	fmt.Println(err, stx.Hash().Hex())
	from, err := types.Sender(signer, stx)
	fmt.Println(from == addr, err)
	js, err := stx.MarshalJSON()
	fmt.Println(string(js), err)
	dyn := types.NewTx(&types.DynamicFeeTx{ChainID: big.NewInt(1), Nonce: 1, To: &to, Gas: 5, GasFeeCap: big.NewInt(9), GasTipCap: big.NewInt(2), Data: []byte{1, 2}})
	raw, err := dyn.MarshalBinary()
	fmt.Println(hexutil.Encode(raw), err, dyn.Type())
	a, err := abi.JSON(strings.NewReader(`[{"type":"function","name":"transfer","inputs":[{"name":"to","type":"address"},{"name":"v","type":"uint256"},{"name":"xs","type":"string[]"}],"outputs":[{"name":"ok","type":"bool"}]}]`))
	fmt.Println(err, a.Methods["transfer"].Sig, hexutil.Encode(a.Methods["transfer"].ID))
	p, err := a.Pack("transfer", to, big.NewInt(77), []string{"x", "yy"})
	fmt.Println(len(p), err, hexutil.Encode(crypto.Keccak256(p)))
	args, err := a.Methods["transfer"].Inputs.Unpack(p[4:])
	fmt.Println(args, err)
	h := &types.Header{Number: big.NewInt(5), Difficulty: big.NewInt(1), GasLimit: 10, Extra: []byte("e")}
	fmt.Println(h.Hash().Hex())
	u := uint256.NewInt(5)
	u.Exp(u, uint256.NewInt(50))
	fmt.Println(u.Dec(), u.Hex())

	cli, err := client.NewClientWithOpts(client.WithHost("tcp://127.0.0.1:1"), client.WithVersion("1.41"))
	fmt.Println(cli.ClientVersion(), cli.DaemonHost(), err)
	cfg := container.Config{Image: "img", Env: []string{"A=1"}, Labels: map[string]string{"k": "v"}}
	j, err := json.Marshal(cfg)
	fmt.Println(string(j), err)
	var back container.Config
	fmt.Println(json.NewDecoder(bytes.NewReader(j)).Decode(&back), back.Image, back.Labels)
	fmt.Println(units.HumanSize(123456789), units.BytesSize(1<<30))
}
