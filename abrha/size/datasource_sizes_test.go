package size_test

import (
	"fmt"
	"strconv"
	"testing"

	"github.com/abrhacom/terraform-provider-abrha/abrha/acceptance"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestAccDataSourceAbrhaSizes_Basic(t *testing.T) {
	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { acceptance.TestAccPreCheck(t) },
		ProviderFactories: acceptance.TestAccProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckDataSourceAbrhaSizesConfigBasic,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDataSourceAbrhaSizesExist("data.abrha_sizes.foobar"),
				),
			},
		},
	})
}

func TestAccDataSourceAbrhaSizes_WithFilterAndSort(t *testing.T) {
	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { acceptance.TestAccPreCheck(t) },
		ProviderFactories: acceptance.TestAccProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccCheckDataSourceAbrhaSizesConfigWithFilterAndSort,
				Check: resource.ComposeTestCheckFunc(
					testAccCheckDataSourceAbrhaSizesExist("data.abrha_sizes.foobar"),
					testAccCheckDataSourceAbrhaSizesFilteredAndSorted("data.abrha_sizes.foobar"),
				),
			},
		},
	})
}

func testAccCheckDataSourceAbrhaSizesExist(n string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]

		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		if rs.Primary.ID == "" {
			return fmt.Errorf("No Record ID is set")
		}

		rawTotal := rs.Primary.Attributes["sizes.#"]
		total, err := strconv.Atoi(rawTotal)
		if err != nil {
			return err
		}

		if total < 1 {
			return fmt.Errorf("No abrha sizes retrieved")
		}

		for i := 0; i < total; i++ {
			speed := rs.Primary.Attributes[fmt.Sprintf("sizes.%d.network_port_speed", i)]
			if speed != "1g" && speed != "10g" && speed != "1g_10g" {
				return fmt.Errorf("unexpected network_port_speed %q for size %d", speed, i)
			}
		}

		return nil
	}
}

func testAccCheckDataSourceAbrhaSizesFilteredAndSorted(n string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[n]

		if !ok {
			return fmt.Errorf("Not found: %s", n)
		}

		rawTotal := rs.Primary.Attributes["sizes.#"]
		total, err := strconv.Atoi(rawTotal)
		if err != nil {
			return err
		}

		stringInSlice := func(value string, slice []string) bool {
			for _, item := range slice {
				if item == value {
					return true
				}
			}
			return false
		}

		var prevSlug string
		var prevPriceMonthly float64
		for i := 0; i < total; i++ {
			slug := rs.Primary.Attributes[fmt.Sprintf("sizes.%d.slug", i)]
			if !stringInSlice(slug, []string{"s-1vcpu-1gb", "s-1vcpu-2gb", "s-2vcpu-2gb", "s-3vcpu-1gb"}) {
				return fmt.Errorf("Slug is not in expected test filter values")
			}
			if prevSlug != "" && prevSlug < slug {
				return fmt.Errorf("Sizes is not sorted by slug in descending order")
			}
			prevSlug = slug

			vcpus := rs.Primary.Attributes[fmt.Sprintf("sizes.%d.vcpus", i)]
			if !stringInSlice(vcpus, []string{"1", "2"}) {
				return fmt.Errorf("Virtual CPU is not in expected test filter values")
			}

			priceMonthly, _ := strconv.ParseFloat(rs.Primary.Attributes[fmt.Sprintf("sizes.%d.price_monthly", i)], 64)
			if prevPriceMonthly > 0 && prevPriceMonthly < priceMonthly {
				return fmt.Errorf("Sizes is not sorted by price monthly in descending order")
			}
			prevPriceMonthly = priceMonthly
		}

		return nil
	}
}

const testAccCheckDataSourceAbrhaSizesConfigBasic = `
data "abrha_sizes" "foobar" {
}`

const testAccCheckDataSourceAbrhaSizesConfigWithFilterAndSort = `
data "abrha_sizes" "foobar" {
  filter {
    key    = "slug"
    values = ["s-1vcpu-1gb", "s-1vcpu-2gb", "s-2vcpu-2gb", "s-3vcpu-1gb"]
  }

  filter {
    key    = "vcpus"
    values = ["1", "2"]
  }

  sort {
    key       = "price_monthly"
    direction = "desc"
  }

  sort {
    key       = "slug"
    direction = "desc"
  }
}`
