ActiveRecord::Schema[8.1].define do
  create_table :users, force: :cascade do |t|
    t.string :email_address, null: false, index: { unique: true }
    t.string :password_digest, null: false
    t.timestamps
  end
  create_table :sessions, force: :cascade do |t|
    t.references :user, null: false
    t.string :ip_address
    t.string :user_agent
    t.timestamps
  end
end
