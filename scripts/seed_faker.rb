#!/usr/bin/env ruby
# frozen_string_literal: true

# Seed departments, users, and profiles via the Seed API (no hard-coded Go data). Doctor and
# nurse display names are generated with Faker (en) for demo listings on the public home page.
#
# Environment:
#   HOSPITAL_BASE      default http://127.0.0.1:8080
#   HOSPITAL_SEED_KEY  must match the Go service; sent as X-Seed-Key
#   SEED_RESET=1       POST /api/v1/seed/reset on startup

require 'faker'
require 'json'
require 'net/http'
require 'uri'
require 'time'

DEMO_PASSWORD = ENV.fetch('HOSPITAL_DEMO_PASSWORD', 'DemoPass123!')
SPECIALTIES = %w[General Cardiology General Surgery Pediatric Pulmonology].freeze

def http_for(uri)
  http = Net::HTTP.new(uri.host, uri.port)
  http.use_ssl = (uri.scheme == 'https')
  http.open_timeout = 5
  http.read_timeout = 15
  http
end

def request_json(method, url, body: nil, headers: {})
  uri = URI(url)
  http = http_for(uri)
  klass = method == :get ? Net::HTTP::Get : Net::HTTP::Post
  req = klass.new(uri)
  headers.each { |k, v| req[k] = v }
  if body
    req['Content-Type'] = 'application/json'
    req.body = JSON.generate(body)
  end
  res = http.request(req)
  unless res.code.to_i.between?(200, 299)
    warn(res.body) if res.body
    raise "HTTP #{res.code} #{method} #{url}"
  end
  return nil if res.body.nil? || res.body.empty?

  JSON.parse(res.body)
end

def main
  base = ENV.fetch('HOSPITAL_BASE', 'http://127.0.0.1:8080').chomp('/')
  key = ENV.fetch('HOSPITAL_SEED_KEY', '').strip
  if key.empty?
    warn 'Set HOSPITAL_SEED_KEY to match the Go service'
    return 1
  end

  hdrs = {
    'X-Seed-Key' => key,
    'Content-Type' => 'application/json'
  }

  begin
    request_json(:get, "#{base}/api/v1/health", headers: hdrs)
  rescue StandardError => e
    warn 'Cannot reach the service; start it with: go run ./cmd/hospital'
    warn e.message
    return 1
  end

  request_json(:post, "#{base}/api/v1/seed/reset", body: {}, headers: hdrs) if ENV['SEED_RESET'] == '1'

  Faker::Config.locale = 'en'
  Faker::Config.random = Random.new(2026)
  rng = Faker::Config.random

  dept_ids = []
  ['Internal Medicine', 'Surgery', 'Pediatrics'].each do |name|
    r = request_json(:post, "#{base}/api/v1/seed/department", body: { 'name' => name }, headers: hdrs)
    dept_ids << r['id']
    puts "Department: #{name} -> #{dept_ids.last}"
  end

  seed_user = lambda do |username, role, display_name|
    r = request_json(
      :post,
      "#{base}/api/v1/seed/user",
      body: {
        'username' => username,
        'password' => DEMO_PASSWORD,
        'role' => role,
        'display_name' => display_name
      },
      headers: hdrs
    )
    uid = r['id']
    puts "  User #{username} (#{role}) -> #{uid}"
    uid
  end

  doc_ids = []
  3.times do |i|
    uname = "doc#{i + 1}"
    uid = seed_user.call(uname, 'doctor', Faker::Name.name)
    dept = dept_ids[i % dept_ids.size]
    spec = SPECIALTIES.sample(random: rng)
    r = request_json(
      :post,
      "#{base}/api/v1/seed/doctor",
      body: { 'user_id' => uid, 'department_id' => dept, 'specialty' => spec },
      headers: hdrs
    )
    did = r['id']
    doc_ids << [uname, did]
    puts "    Doctor profile: #{did}"
  end

  4.times do |i|
    uname = "nurse#{i + 1}"
    uid = seed_user.call(uname, 'nurse', Faker::Name.name)
    dept = dept_ids[(i + 1) % dept_ids.size]
    r = request_json(
      :post,
      "#{base}/api/v1/seed/nurse",
      body: { 'user_id' => uid, 'department_id' => dept },
      headers: hdrs
    )
    puts "    Nurse profile: #{r['id']}"
  end

  patient_pids = []
  5.times do |i|
    uname = "pat#{i + 1}"
    uid = seed_user.call(uname, 'patient', Faker::Name.name)
    r = request_json(
      :post,
      "#{base}/api/v1/seed/patient",
      body: { 'user_id' => uid, 'phone' => Faker::PhoneNumber.phone_number, 'record_no' => '' },
      headers: hdrs
    )
    pid = r['id']
    patient_pids << pid
    puts "    Patient profile: #{pid}"
  end

  8.times do
    doc = doc_ids.sample(random: rng)[1]
    pat = patient_pids.sample(random: rng)
    days = Faker::Number.between(from: 1, to: 20)
    hours = Faker::Number.between(from: 9, to: 16)
    now = Time.now.getlocal('+08:00')
    when_time = now + (days * 86_400) + (hours * 3600)
    when_time = Time.new(
      when_time.year, when_time.month, when_time.day, when_time.hour,
      0, 0, when_time.utc_offset
    )
    request_json(
      :post,
      "#{base}/api/v1/seed/appointment",
      body: {
        'patient_id' => pat,
        'doctor_id' => doc,
        'scheduled' => when_time.iso8601,
        'note' => Faker::Lorem.sentence(word_count: 5)
      },
      headers: hdrs
    )
  end

  dstruct = request_json(:get, "#{base}/api/v1/doctors", headers: hdrs)
  3.times do
    doc = doc_ids.sample(random: rng)[1]
    pat = patient_pids.sample(random: rng)
    row = dstruct.find { |d| d['id'] == doc }
    dept_id = row&.fetch('department_id', nil)
    dept_id = dept_ids[0] if dept_id.nil? || dept_id.to_s.empty?
    request_json(
      :post,
      "#{base}/api/v1/seed/visit",
      body: {
        'patient_id' => pat,
        'doctor_id' => doc,
        'department_id' => dept_id,
        'chief_complaint' => Faker::Lorem.sentence(word_count: 6)
      },
      headers: hdrs
    )
  end

  puts 'Done. Log in with the bootstrap admin or doc*/nurse*/pat* (password from HOSPITAL_DEMO_PASSWORD).'
  0
end

exit(main || 0)
