# A local demo account, documented in the README.
User.find_or_create_by!(email_address: "ada@example.com") { |u| u.password = "correct-horse-demo" }
