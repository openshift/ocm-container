package rosaboundary

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestRosaBoundary(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "RosaBoundary Suite")
}
