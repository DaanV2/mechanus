package infrastructure_test

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/DaanV2/mechanus/server/infrastructure/persistence"
	"github.com/DaanV2/mechanus/server/infrastructure/persistence/models"
	util_test "github.com/DaanV2/mechanus/server/tests/util"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"gorm.io/gorm"
)

var _ = Describe("Concurrent writes", func() {
	It("all succeed while others read and write", func(ctx SpecContext) {
		db := util_test.CreateIntegrationDatabase(ctx)

		Expect(concurrently(32, func(i int) error {
			for j := range 10 {
				if err := db.WithContext(ctx).Create(&models.KeyValue{Key: fmt.Sprintf("row-%d-%d", i, j)}).Error; err != nil {
					return fmt.Errorf("creating: %w", err)
				}
				if err := countRows(ctx, db); err != nil {
					return err
				}
			}

			return nil
		})).To(Succeed())
	})

	It("succeed in transactions that read before they write", func(ctx SpecContext) {
		db := util_test.CreateIntegrationDatabase(ctx)

		Expect(concurrently(8, func(i int) error {
			return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
				var count int64
				if err := tx.Model(&models.KeyValue{}).Count(&count).Error; err != nil {
					return fmt.Errorf("counting: %w", err)
				}
				// Lets the others read too, before anyone writes
				time.Sleep(20 * time.Millisecond)

				return tx.Create(&models.KeyValue{Key: fmt.Sprintf("row-%d", i)}).Error
			})
		})).To(Succeed())
	})

	It("wait for a write that takes longer than a few seconds", func(ctx SpecContext) {
		db := util_test.CreateIntegrationDatabase(ctx)
		locked := make(chan struct{})

		Expect(concurrently(2, func(i int) error {
			if i == 1 {
				<-locked

				return db.WithContext(ctx).Create(&models.KeyValue{Key: "waiting"}).Error
			}

			return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
				err := tx.Create(&models.KeyValue{Key: "slow"}).Error
				close(locked)
				// Longer than the driver waits by itself
				time.Sleep(6 * time.Second)

				return err
			})
		})).To(Succeed())
	})
})

func countRows(ctx context.Context, db *persistence.DB) error {
	var rows []models.KeyValue
	if err := db.WithContext(ctx).Find(&rows).Error; err != nil {
		return fmt.Errorf("reading: %w", err)
	}

	return nil
}

// concurrently runs n of work at the same time, and returns the first error
func concurrently(n int, work func(i int) error) error {
	errs := make(chan error, n)
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() { errs <- work(i) })
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			return err
		}
	}

	return nil
}
