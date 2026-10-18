package tunnel

import (
	"fmt"
	"log/slog"
	"net"
	"sync/atomic"

	"github.com/avanha/pmaas-plugin-hetunnelbroker/entities"
	spicommon "github.com/avanha/pmaas-spi/common"
)

type Stub struct {
	log                    *slog.Logger
	pmaasEntityId          string
	closeFn                func() error
	entityWrapperReference atomic.Pointer[spicommon.ThreadSafeEntityWrapper[entities.Tunnel]]
}

func NewStub(log *slog.Logger, pmaasEntityId string, entityWrapper *spicommon.ThreadSafeEntityWrapper[entities.Tunnel]) *Stub {
	stub := &Stub{
		log:           log,
		pmaasEntityId: pmaasEntityId,
	}

	stub.entityWrapperReference.Store(entityWrapper)

	stub.closeFn = func() error {
		if stub.entityWrapperReference.CompareAndSwap(entityWrapper, nil) {
			stub.closeFn = nil
			return nil
		}

		return fmt.Errorf("failed to clear entity wrapper, current value does not match expected value")
	}

	return stub
}

func (s *Stub) Close() {
	closeFn := s.closeFn

	if closeFn == nil {
		return
	}

	err := closeFn()

	if err != nil {
		s.log.Error("failed to close Stub", "name", s.Name(), "error", err)
	}
}

func (s *Stub) Name() string {
	return spicommon.ThreadSafeEntityWrapperExecValueFunc(
		s.entityWrapperReference.Load(),
		func(target entities.Tunnel) string { return target.Name() })
}

func (s *Stub) UpdateClientIpV4Address(value net.IP) error {
	return spicommon.ThreadSafeEntityWrapperExecValueFunc(
		s.entityWrapperReference.Load(),
		func(target entities.Tunnel) error { return target.UpdateClientIpV4Address(value) })
}
