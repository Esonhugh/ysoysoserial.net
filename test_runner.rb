require 'json'
require_relative 'ruby/dot_net_deserialization'

# This script generates payloads for various gadget chains and formatters
# to be used as a baseline for testing the Go implementation.

def generate_payload(cmd, gadget_chain_sym, formatter_sym)
  # Handle ObjectDataProvider which is special and works with JsonNetFormatter
  if gadget_chain_sym == :ObjectDataProvider
    if formatter_sym != :JsonNetFormatter
      raise "ObjectDataProvider gadget chain only works with JsonNetFormatter"
    end
    payload_obj = MS::NRBF::DotNetDeserialization::GadgetChains::ObjectDataProvider.generate(cmd)
    return MS::NRBF::DotNetDeserialization::Formatters::JsonNetFormatter.generate(payload_obj)
  end

  # Handle all other gadget chains that produce a SerializedStream
  stream = MS::NRBF::DotNetDeserialization.generate_gadget_chain(cmd, gadget_chain: gadget_chain_sym)
  MS::NRBF::DotNetDeserialization.generate_formatted(stream, formatter: formatter_sym)
end

if ARGV.length != 3
  puts "Usage: ruby test_runner.rb <cmd> <gadget_chain> <formatter>"
  exit 1
end

cmd = ARGV[0]
gadget_chain = ARGV[1].to_sym
formatter = ARGV[2].to_sym

begin
  puts generate_payload(cmd, gadget_chain, formatter)
rescue => e
  STDERR.puts "Error generating payload: #{e.message}"
  exit 1
end
