package version

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewConstraints(t *testing.T) {
	tests := []struct {
		constraint string
		wantErr    bool
	}{
		// https://github.com/pypa/packaging/blob/28d2fa0742747cda4bc4530b2a5bc919b7382039/tests/test_specifiers.py#L31-L42
		{"~=2.0", false},
		{"==2.1.*", false},
		{"==2.1.0.3", false},
		{"!=2.2.*", false},
		{"!=2.2.0.5", false},
		{"<=5", false},
		{">=7.9a1", false},
		{"<1.0.dev1", false},
		{">2.0.post1", false},

		// TODO
		// {"===lolwat", false},

		// https://github.com/pypa/packaging/blob/28d2fa0742747cda4bc4530b2a5bc919b7382039/tests/test_specifiers.py#L50-L86
		// Operator-less specifier
		{"2.0", false}, // go-pep-440-version permits this case

		// Invalid operator
		{"=>2.0", true},

		//Version-less specifier
		{"==", true},

		// Local segment on operators which don't support them
		{"~=1.0+5", true},
		{">=1.0+deadbeef", true},
		{"<=1.0+abc123", true},
		{">1.0+watwat", true},
		{"<1.0+1.0", true},

		// Prefix matching on operators which don't support them
		{"~=1.0.*", true},
		{">=1.0.*", true},
		{"<=1.0.*", true},
		{">1.0.*", true},
		{"<1.0.*", true},

		// Combination of local and prefix matching on operators which do
		// support one or the other
		{"==1.0.*+5", true},
		{"!=1.0.*+deadbeef", true},

		// Prefix matching cannot be used inside of a local version
		{"==1.0+5.*", true},
		{"!=1.0+deadbeef.*", true},

		// Prefix matching must appear at the end
		{"==1.0.*.5", true},

		// Compatible operator requires 2 digits in the release operator
		{"~=1", true},

		// Cannot use a prefix matching after a .devN version
		{"==1.0.dev1.*", true},
		{"!=1.0.dev1.*", true},
	}
	for _, tt := range tests {
		t.Run(tt.constraint, func(t *testing.T) {
			_, err := NewSpecifiers(tt.constraint)
			if tt.wantErr {
				assert.NotNil(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestVersion_Check(t *testing.T) {
	tests := []struct {
		version string
		spec    string
		want    bool
	}{
		// Test the equality operation
		{"2.0", "==2", true},
		{"2.0", "==2.0", true},
		{"2.0", "==2.0.0", true},
		{"2.0+deadbeef", "==2", true},
		{"2.0+deadbeef", "==2.0", true},
		{"2.0+deadbeef", "==2.0.0", true},
		{"2.0+deadbeef", "==2+deadbeef", true},
		{"2.0+deadbeef", "==2.0+deadbeef", true},
		{"2.0+deadbeef", "==2.0.0+deadbeef", true},
		{"2.0+deadbeef.0", "==2.0.0+deadbeef.00", true},

		// Test the equality operation with a prefix
		{"2.dev1", "==2.*", true},
		{"2a1", "==2.*", true},
		{"2a1.post1", "==2.*", true},
		{"2b1", "==2.*", true},
		{"2b1.dev1", "==2.*", true},
		{"2c1", "==2.*", true},
		{"2c1.post1.dev1", "==2.*", true},
		{"2rc1", "==2.*", true},
		{"2", "==2.*", true},
		{"2.0", "==2.*", true},
		{"2.0.0", "==2.*", true},
		{"2.0.post1", "==2.0.post1.*", true},
		{"2.0.post1.dev1", "==2.0.post1.*", true},
		{"2.1+local.version", "==2.1.*", true},

		// Test the in-equality operation
		{"2.1", "!=2", true},
		{"2.1", "!=2.0", true},
		{"2.0.1", "!=2", true},
		{"2.0.1", "!=2.0", true},
		{"2.0.1", "!=2.0.0", true},
		{"2.0", "!=2.0+deadbeef", true},

		// Test the in-equality operation with a prefix
		{"2.0", "!=3.*", true},
		{"2.1", "!=2.0.*", true},

		// Test the greater than equal operation
		{"2.0", ">=2", true},
		{"2.0", ">=2.0", true},
		{"2.0", ">=2.0.0", true},
		{"2.0.post1", ">=2", true},
		{"2.0.post1.dev1", ">=2", true},
		{"3", ">=2", true},

		// Test the less than equal operation
		{"2.0", "<=2", true},
		{"2.0", "<=2.0", true},
		{"2.0", "<=2.0.0", true},
		{"2.0.dev1", "<=2", true},
		{"2.0a1", "<=2", true},
		{"2.0a1.dev1", "<=2", true},
		{"2.0b1", "<=2", true},
		{"2.0b1.post1", "<=2", true},
		{"2.0c1", "<=2", true},
		{"2.0c1.post1.dev1", "<=2", true},
		{"2.0rc1", "<=2", true},
		{"1", "<=2", true},

		// Test the greater than operation
		{"3", ">2", true},
		{"2.1", ">2.0", true},
		{"2.0.1", ">2", true},
		{"2.1.post1", ">2", true},
		{"2.1+local.version", ">2", true},

		// Test the less than operation
		{"1", "<2", true},
		{"2.0", "<2.1", true},
		{"2.0.dev0", "<2.1", true},

		// Test the compatibility operation
		{"1", "~=1.0", true},
		{"1.0.1", "~=1.0", true},
		{"1.1", "~=1.0", true},
		{"1.9999999", "~=1.0", true},

		// Test that epochs are handled sanely
		{"2!1.0", "~=2!1.0", true},
		{"2!1.0", "==2!1.*", true},
		{"2!1.0", "==2!1.0", true},
		{"2!1.0", "!=1.0", true},
		{"1.0", "!=2!1.0", true},
		{"1.0", "<=2!0.1", true},
		{"2!1.0", ">=2.0", true},
		{"1.0", "<2!0.1", true},
		{"2!1.0", ">2.0", true},

		// Test some normalization rules
		{"2.0.5", ">2.0dev", true},

		// Test the equality operation
		{"2.1", "==2", false},
		{"2.1", "==2.0", false},
		{"2.1", "==2.0.0", false},
		{"2.0", "==2.0+deadbeef", false},

		//Test the equality operation with a prefix
		{"2.0", "==3.*", false},
		{"2.1", "==2.0.*", false},

		// Test the in-equality operation
		{"2.0", "!=2", false},
		{"2.0", "!=2.0", false},
		{"2.0", "!=2.0.0", false},
		{"2.0+deadbeef", "!=2", false},
		{"2.0+deadbeef", "!=2.0", false},
		{"2.0+deadbeef", "!=2.0.0", false},
		{"2.0+deadbeef", "!=2+deadbeef", false},
		{"2.0+deadbeef", "!=2.0+deadbeef", false},
		{"2.0+deadbeef", "!=2.0.0+deadbeef", false},
		{"2.0+deadbeef.0", "!=2.0.0+deadbeef.00", false},

		// Test the in-equality operation with a prefix
		{"2.dev1", "!=2.*", false},
		{"2a1", "!=2.*", false},
		{"2a1.post1", "!=2.*", false},
		{"2b1", "!=2.*", false},
		{"2b1.dev1", "!=2.*", false},
		{"2c1", "!=2.*", false},
		{"2c1.post1.dev1", "!=2.*", false},
		{"2rc1", "!=2.*", false},
		{"2", "!=2.*", false},
		{"2.0", "!=2.*", false},
		{"2.0.0", "!=2.*", false},
		{"2.0.post1", "!=2.0.post1.*", false},
		{"2.0.post1.dev1", "!=2.0.post1.*", false},

		//Test the greater than equal operation
		{"2.0.dev1", ">=2", false},
		{"2.0a1", ">=2", false},
		{"2.0a1.dev1", ">=2", false},
		{"2.0b1", ">=2", false},
		{"2.0b1.post1", ">=2", false},
		{"2.0c1", ">=2", false},
		{"2.0c1.post1.dev1", ">=2", false},
		{"2.0rc1", ">=2", false},
		{"1", ">=2", false},

		// Test the less than equal operation
		{"2.0.post1", "<=2", false},
		{"2.0.post1.dev1", "<=2", false},
		{"3", "<=2", false},

		// Test the greater than operation
		{"1", ">2", false},
		{"2.0.dev1", ">2", false},
		{"2.0a1", ">2", false},
		{"2.0a1.post1", ">2", false},
		{"2.0b1", ">2", false},
		{"2.0b1.dev1", ">2", false},
		{"2.0c1", ">2", false},
		{"2.0c1.post1.dev1", ">2", false},
		{"2.0rc1", ">2", false},
		{"2.0", ">2", false},
		{"2.0.post1", ">2", false},
		{"2.0.post1.dev1", ">2", false},
		{"2.0+local.version", ">2", false},

		// Test the less than operation
		{"2.0.dev1", "<2", false},
		{"2.0a1", "<2", false},
		{"2.0a1.post1", "<2", false},
		{"2.0b1", "<2", false},
		{"2.0b2.dev1", "<2", false},
		{"2.0c1", "<2", false},
		{"2.0c1.post1.dev1", "<2", false},
		{"2.0rc1", "<2", false},
		{"2.0", "<2", false},
		{"2.post1", "<2", false},
		{"2.post1.dev1", "<2", false},
		{"3", "<2", false},

		// Test the compatibility operation
		{"2.0", "~=1.0", false},
		{"1.1.0", "~=1.0.0", false},
		{"1.1.post1", "~=1.0.0", false},

		// Test that epochs are handled sanely
		{"1.0", "~=2!1.0", false},
		{"2!1.0", "~=1.0", false},
		{"2!1.0", "==1.0", false},
		{"1.0", "==2!1.0", false},
		{"2!1.0", "==1.*", false},
		{"1.0", "==2!1.*", false},
		{"2!1.0", "!=2!1.0", false},

		// local versions
		{"1.0.0+local", "==1.0.0", true},
		{"1.0.0+local", "!=1.0.0", false},
		{"1.0.0+local", "<=1.0.0", true},
		{"1.0.0+local", ">=1.0.0", true},
		{"1.0.0+local", "<1.0.0", false},
		{"1.0.0+local", ">1.0.0", false},

		// and operators
		{"1.0", ">= 1.0, != 1.3.4.*, < 2.0", true},
		{"1.0", "~= 0.9, >= 1.0, != 1.3.4.*, < 2.0", false},
		{"0.9", "~= 0.9, != 1.3.4.*, < 2.0", true},
		{"2.0", ">= 1.0, != 1.3.4.*, < 2.0", false},
		{"1.3.4", ">= 1.0, != 1.3.4.*, < 2.0", false},

		// or operators
		{"1.0", "~= 0.9, >= 1.0, != 1.3.4.*, < 2.0 || ==1.0", true},
		{"1.0", "~= 0.9, >= 1.0, != 1.3.4.*, < 2.0 || !=1.0", false},

		// Test the equality operation not defined in PEP 440
		{"2.0", "2", true},
		{"2.0", "2.0", true},
		{"2.0", "2.0.0", true},
		{"2.1", "2", false},
		{"2.1", "2.0", false},
		{"2.1", "2.0.0", false},
		{"2.0", "2.0+deadbeef", false},
		{"2.0", "=2", true},
		{"2.0", "=2.0", true},
		{"2.0", "=2.0.0", true},
		{"2.1", "=2", false},
		{"2.1", "=2.0", false},
		{"2.1", "=2.0.0", false},
		{"2.0", "=2.0+deadbeef", false},
		{"2.0", "*", true},

		// space separated
		{"1.0", ">= 1.0 != 1.3.4.* < 2.0", true},
		{"1.0", "~= 0.9 >= 1.0 != 1.3.4.* < 2.0", false},
		{"0.9", "~= 0.9 != 1.3.4.* < 2.0", true},
		{"2.0", ">= 1.0 != 1.3.4.* < 2.0", false},
		{"1.3.4", ">= 1.0 != 1.3.4.* < 2.0", false},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%s %s", tt.version, tt.spec), func(t *testing.T) {
			c, err := NewSpecifiers(tt.spec)
			require.NoError(t, err)

			v, err := Parse(tt.version)
			require.NoError(t, err)

			assert.Equal(t, tt.want, c.Check(v))
		})
	}
}

func TestVersion_CheckWithPreRelease(t *testing.T) {
	tests := []struct {
		version string
		spec    string
		want    bool
	}{
		{"1.3.4", "< 2.0", true},
		{"2.0a1", "<2", true},
		{"2.1a1", "<2", false},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%s %s", tt.version, tt.spec), func(t *testing.T) {
			c, err := NewSpecifiers(tt.spec, WithPreRelease(true))
			require.NoError(t, err)

			v, err := Parse(tt.version)
			require.NoError(t, err)

			assert.Equal(t, tt.want, c.Check(v))
		})
	}
}

func TestVersion_CheckAllowLocalSpecifier(t *testing.T) {
	tests := []struct {
		name    string
		version string
		spec    string
		want    bool
	}{
		// Basic local version comparison with >=
		{"gte with matching local", "3.2.25+local.1", ">= 3.2.25+local.1", true},
		{"gte with higher local", "3.2.25+local.2", ">= 3.2.25+local.1", true},
		{"gte with lower local", "3.2.25+local.0", ">= 3.2.25+local.1", false},
		{"gte with higher release", "3.2.26+local.1", ">= 3.2.25+local.1", true},
		{"gte with lower release", "3.2.24+local.1", ">= 3.2.25+local.1", false},

		// Basic local version comparison with <=
		{"lte with matching local", "3.2.25+local.1", "<= 3.2.25+local.1", true},
		{"lte with higher local", "3.2.25+local.2", "<= 3.2.25+local.1", false},
		{"lte with lower local", "3.2.25+local.0", "<= 3.2.25+local.1", true},

		// Basic local version comparison with >
		{"gt with matching local", "3.2.25+local.1", "> 3.2.25+local.1", false},
		{"gt with higher local", "3.2.25+local.2", "> 3.2.25+local.1", true},
		{"gt with lower local", "3.2.25+local.0", "> 3.2.25+local.1", false},

		// Basic local version comparison with <
		{"lt with matching local", "3.2.25+local.1", "< 3.2.25+local.1", false},
		{"lt with higher local", "3.2.25+local.2", "< 3.2.25+local.1", false},
		{"lt with lower local", "3.2.25+local.0", "< 3.2.25+local.1", true},

		// Range with local versions
		{"range with local in bounds", "3.2.25+local.1", ">= 3.2.25+local.1, < 4.0.0", true},
		{"range with local higher", "3.2.25+local.5", ">= 3.2.25+local.1, < 4.0.0", true},
		{"range with local lower", "3.2.25+local.0", ">= 3.2.25+local.1, < 4.0.0", false},
		{"range with release higher", "3.3.0+local.1", ">= 3.2.25+local.1, < 4.0.0", true},
		{"range with release too high", "4.0.0+local.1", ">= 3.2.25+local.1, < 4.0.0", false},

		// Compatible operator with local
		{"compatible with local", "1.5.0+local.1", "~= 1.4+local.1", true},
		{"compatible with local lower", "1.3.0+local.1", "~= 1.4+local.1", false},

		// Version without local against spec with local
		{"no local version against local spec", "3.2.25", ">= 3.2.25+local.1", false},
		{"no local version higher release", "3.2.26", ">= 3.2.25+local.1", true},

		// Strict equality with local versions (WithLocalVersion changes behavior)
		{"eq local vs no local in spec", "2.0.0+local", "== 2.0.0", false},
		{"eq no local vs local in spec", "2.0.0", "== 2.0.0+local", false},
		{"eq matching local", "2.0.0+local", "== 2.0.0+local", true},
		{"eq different local", "2.0.0+local.1", "== 2.0.0+local.2", false},
		{"eq no local both sides", "2.0.0", "== 2.0.0", true},

		// Strict inequality with local versions
		{"ne local vs no local in spec", "2.0.0+local", "!= 2.0.0", true},
		{"ne no local vs local in spec", "2.0.0", "!= 2.0.0+local", true},
		{"ne matching local", "2.0.0+local", "!= 2.0.0+local", false},
		{"ne different local", "2.0.0+local.1", "!= 2.0.0+local.2", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, err := NewSpecifiers(tt.spec, AllowLocalSpecifier(true))
			require.NoError(t, err)

			v, err := Parse(tt.version)
			require.NoError(t, err)

			assert.Equal(t, tt.want, c.Check(v))
		})
	}
}

func TestAllowLocalSpecifier_SpecifierValidation(t *testing.T) {
	tests := []struct {
		name    string
		spec    string
		wantErr bool
	}{
		// These should work with AllowLocalSpecifier
		{"gte with local", ">= 1.0+local", false},
		{"lte with local", "<= 1.0+local", false},
		{"gt with local", "> 1.0+local", false},
		{"lt with local", "< 1.0+local", false},
		{"compatible with local", "~= 1.0+local", false},

		// These already work without AllowLocalSpecifier
		{"eq with local", "== 1.0+local", false},
		{"ne with local", "!= 1.0+local", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewSpecifiers(tt.spec, AllowLocalSpecifier(true))
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestNewSpecifiersASCIICase(t *testing.T) {
	tests := []struct {
		spec     string
		matching string
		other    string
	}{
		{"==1.0DEV", "1.0.dev0", "1.0.dev1"},
		{"==1.0-DeV_2", "1.0.dev2", "1.0.dev3"},
		{"==1.0A1", "1.0a1", "1.0a2"},
		{"==1.0B2", "1.0b2", "1.0b3"},
		{"==1.0rC3", "1.0rc3", "1.0rc4"},
		{"==1.0PoSt4", "1.0.post4", "1.0.post5"},
		{"==1.0ReV5", "1.0.post5", "1.0.post6"},
		{"==V1.0", "1.0", "1.1"},
		{"==1.0+LoCaL.1", "1.0+local.1", "1.0+local.2"},
		{"==V1.0RC1.POST2.DEV3+LoCaL.4", "1.0rc1.post2.dev3+local.4", "1.0rc1.post2.dev3+local.5"},
		{">=1.0PoSt1,<2.0", "1.0.post2", "1.0"},
		{"==1.0DEV||==2.0RC1", "2.0rc1", "1.0.dev1"},
		{"1.0DEV", "1.0.dev0", "1.0.dev1"},
		{"=1.0DEV", "1.0.dev0", "1.0.dev1"},
		{"==1.0dev", "1.0.dev0", "1.0.dev1"},
		{"==1.0+local.1", "1.0+local.1", "1.0+local.2"},
	}
	for _, tt := range tests {
		t.Run(tt.spec, func(t *testing.T) {
			s, err := NewSpecifiers(tt.spec)
			require.NoError(t, err)
			assert.Equal(t, tt.spec, s.String())
			assert.True(t, s.Check(MustParse(tt.matching)))
			assert.False(t, s.Check(MustParse(tt.other)))
		})
	}
}

func TestNewSpecifiersASCIICaseOptions(t *testing.T) {
	tests := []struct {
		name    string
		spec    string
		version string
		opts    []SpecifierOption
		want    bool
	}{
		{"prerelease excluded", "<2.0POST1", "2.0rc1", nil, false},
		{"prerelease included", "<2.0POST1", "2.0rc1", []SpecifierOption{WithPreRelease(true)}, true},
		{"local allowed", ">=1.0+LOCAL.1", "1.0+local.2", []SpecifierOption{AllowLocalSpecifier(true)}, true},
		{"lower local", ">=1.0+LOCAL.1", "1.0+local.0", []SpecifierOption{AllowLocalSpecifier(true)}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, err := NewSpecifiers(tt.spec, tt.opts...)
			require.NoError(t, err)
			assert.Equal(t, tt.spec, s.String())
			assert.Equal(t, tt.want, s.Check(MustParse(tt.version)))
		})
	}
}

func TestNewSpecifiersASCIICaseInvalid(t *testing.T) {
	for _, spec := range []string{
		"==1.0poſt1",
		"==1.0+K",
		"==1.0+ſ",
		"==1.0+İ",
		"==1.0+ı",
		"==1.０DEV",
		"==1.0DEVx",
		"==1.0DEV1.*",
		"==1.0+LOCAL.*",
		">=1.0+LOCAL",
		"==1.0FINAL",
	} {
		t.Run(spec, func(t *testing.T) {
			_, err := NewSpecifiers(spec)
			assert.Error(t, err)
		})
	}
}
