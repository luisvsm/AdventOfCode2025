PROJECT_ROOT = File.expand_path('..', __dir__)

def process_file(relative_path, line_processor)
  path = File.join(PROJECT_ROOT, relative_path)
  File.foreach(path) do |line|
    line_processor.call(line.chomp)
  end
end

value = ARGV[0]
input_file = ARGV[1]

if value.nil? || input_file.nil?
  puts 'Usage: ruby main.rb <value> <input_file>'
  exit 1
end

DIAL_SIZE = 100

def rotate_left(position, distance)
  new_position = (position - distance) % DIAL_SIZE
  zero_crossings = (position - 1) / DIAL_SIZE -
                   (position - distance - 1) / DIAL_SIZE
  [new_position, zero_crossings]
end

def rotate_right(position, distance)
  new_position = (position + distance) % DIAL_SIZE
  zero_crossings = (position + distance) / DIAL_SIZE - position / DIAL_SIZE
  [new_position, zero_crossings]
end

def rotate_dial(position, instruction)
  direction = instruction[0]
  distance = instruction[1..].to_i

  case direction
  when 'L' then rotate_left(position, distance)
  when 'R' then rotate_right(position, distance)
  else raise ArgumentError, "Unknown rotation direction: #{direction}"
  end
end

puts "Value: #{value}"
puts "Input file: #{input_file}"

position = value.to_i
zero_count = 0
process_file(input_file, lambda do |line|
  position, zero_crossings = rotate_dial(position, line)
  zero_count += zero_crossings
end)

puts "Final position: #{position}"
puts "Times landed on 0: #{zero_count}"
