package auth

import (
	"encoding/csv"
	"log"
	"os"

	"github.com/casbin/casbin/v3"
	gormadapter "github.com/casbin/gorm-adapter/v3"
	"github.com/silly/testProject/internal/common"
	"github.com/silly/testProject/internal/config"
	"gorm.io/gorm"
)

var app *config.AppConfig

var JWTKey = []byte(os.Getenv("HMAC_SECRET"))

// Function called in main.go to connect app state to current file
func SetState(a *config.AppConfig) {
	app = a
}

// Setup RBAC enforcer based using gorm client. Connects to DB and builds base policy
func EnforcerSetup(db *gorm.DB, setupDefaultPolicy bool) (*config.AuthEnforcer, error) {
	// Build adapter
	adapter, err := gormadapter.NewAdapterByDB(db)
	if err != nil {
		return nil, err
	}

	// Build path to policy model
	rbacModelPath := common.BuildPathFromWorkingDirectory("/internal/auth/rbac_model.conf")

	// Initialize RBAC Authorization
	enforcer, err := casbin.NewEnforcer(rbacModelPath, adapter)
	if err != nil {
		return nil, err
	}

	// If setupDefaultPolicy is true
	if setupDefaultPolicy {
		// Create default policies if not already detected within system
		SetupDefaultCasbinPolicy(enforcer)
	}

	// else
	return &config.AuthEnforcer{Enforcer: enforcer, Adapter: adapter}, nil
}

// Set up policy settings in DB for casbin rules
func SetupDefaultCasbinPolicy(enforcer *casbin.Enforcer) {
	// Build path to default policies CSV file
	pathToPolicies := common.BuildPathFromWorkingDirectory("/internal/auth/rbac_policy.csv")
	// Open the CSV file
	f, err := os.Open(pathToPolicies)
	if err != nil {
		panic(err)
	}
	defer f.Close()

	// Create a new reader
	r := csv.NewReader(f)

	// Set the comment character for the reader to ignore
	r.Comment = '#'
	// Set the fields per record to -1 to allow for variable number of fields
	// This is because we have both policies and grouping policies in the same file
	r.FieldsPerRecord = -1

	// Iterate through the records
	for {
		// Read each record from csv
		record, err := r.Read()
		if err != nil {
			break
		}

		// Switch based on the value of the first column
		switch record[0] {
		case "p":
			// If the first column is "p", then it is a policy
			// Map the record to a Policy struct
			policy := Policy{
				PType:   record[0],
				Subject: record[1],
				Object:  record[2],
				Action:  record[3],
			}

			// Check if the policy already exists
			hasPolicy, err := enforcer.HasPolicy(policy.Subject, policy.Object, policy.Action)
			if err != nil {
				log.Printf("Error checking policy: %v", err)
				continue
			}

			// If the policy does not exist, add it
			if !hasPolicy {
				success, err := enforcer.AddPolicy(policy.Subject, policy.Object, policy.Action)
				if err != nil || !success {
					log.Printf("Policy was not added: %v", policy)
					continue
				}
			}

		case "g":
			// If the first column is "g", then it is a grouping policy
			// Map the record to a GroupingPolicy struct
			groupingPolicy := GroupingPolicy{
				PType: record[0],
				User:  record[1],
				Role:  record[2],
			}

			// Check if the grouping policy already exists
			hasGroupingPolicy, err := enforcer.HasGroupingPolicy(groupingPolicy.User, groupingPolicy.Role)
			if err != nil {
				log.Printf("Error checking grouping policy: %v", err)
				continue
			}

			// If the grouping policy does not exist, add it
			if !hasGroupingPolicy {
				success, err := enforcer.AddGroupingPolicy(groupingPolicy.User, groupingPolicy.Role)
				if err != nil || !success {
					log.Printf("Grouping policy was not added: %v", groupingPolicy)
					continue
				}
			}

		case "g2":
			// Form a named grouping policy
			namedGroupingPolicy := GroupingPolicy{
				PType: record[0],
				User:  record[1],
				Role:  record[2],
			}

			// Check if the grouping policy already exists
			hasGroupingPolicy, err := enforcer.HasNamedGroupingPolicy(record[0], namedGroupingPolicy.User, namedGroupingPolicy.Role)
			if err != nil {
				log.Printf("Error checking named grouping policy: %v", err)
				continue
			}

			// If the grouping policy does not exist, add it
			if !hasGroupingPolicy {
				success, err := enforcer.AddNamedGroupingPolicy(record[0], namedGroupingPolicy.User, namedGroupingPolicy.Role)
				if err != nil || !success {
					log.Printf("Grouping policy was not added: %v", namedGroupingPolicy)
					continue
				}
			}
		}
	}
}
