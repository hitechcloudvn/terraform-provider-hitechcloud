resource "hitechcloud_gpu_server" "train" {
  product_id       = "3201"
  cycle            = "m"
  label            = "training"
  pay_with_balance = true
  power_state      = "stopped" # keep it off until needed
}
