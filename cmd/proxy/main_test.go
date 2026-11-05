package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"net/http"
	"os"
	"os/signal"
	"testing"
	"time"

	"github.com/multiversx/mx-chain-proxy-go/data"
	"github.com/stretchr/testify/require"
)

type shutdownCounter struct{ calls int }

func (c *shutdownCounter) Close() error { c.calls++; return nil }

func TestWaitForServerShutdown_ClosesComponents(t *testing.T) {
	// A separate registration prevents an interrupt arriving before the function's
	// registration from terminating the test process. No server is started.
	// This test is serial because signal registrations belong to the process.
	interrupts := make(chan os.Signal, 1)
	signal.Notify(interrupts, os.Interrupt)
	defer signal.Stop(interrupts)
	defer signal.Reset(os.Interrupt)
	stop := make(chan struct{})
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		ticker := time.NewTicker(time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				process, err := os.FindProcess(os.Getpid())
				if err == nil {
					_ = process.Signal(os.Interrupt)
				}
			}
		}
	}()
	components := data.NewClosableComponentsHandler()
	counter := &shutdownCounter{}
	components.Add(counter)
	waitForServerShutdown(&http.Server{}, components)
	close(stop)
	<-finished
	require.Equal(t, 1, counter.calls)
}

// Check the actual registration without starting a proxy or installing a test signal handler.
func TestWaitForServerShutdown_BufferedSignalRegistration(t *testing.T) {
	f, err := parser.ParseFile(token.NewFileSet(), "main.go", nil, 0)
	require.NoError(t, err)
	var body *ast.BlockStmt
	for _, decl := range f.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok && fn.Name.Name == "waitForServerShutdown" {
			body = fn.Body
		}
	}
	require.NotNil(t, body)
	allocation, ok := body.List[0].(*ast.AssignStmt)
	require.True(t, ok)
	require.Equal(t, "quit", allocation.Lhs[0].(*ast.Ident).Name)
	makeCall, ok := allocation.Rhs[0].(*ast.CallExpr)
	require.True(t, ok)
	require.Equal(t, "make", makeCall.Fun.(*ast.Ident).Name)
	require.Len(t, makeCall.Args, 2, "signal.Notify requires a buffered channel to retain a pending signal")
	capacity, ok := makeCall.Args[1].(*ast.BasicLit)
	require.True(t, ok)
	require.Equal(t, "1", capacity.Value)
	notify := body.List[1].(*ast.ExprStmt).X.(*ast.CallExpr)
	require.Equal(t, "signal", notify.Fun.(*ast.SelectorExpr).X.(*ast.Ident).Name)
	require.Equal(t, "Notify", notify.Fun.(*ast.SelectorExpr).Sel.Name)
	require.Equal(t, "quit", notify.Args[0].(*ast.Ident).Name)
}
