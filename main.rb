require_relative 'ruby/dot_net_deserialization'
require_relative 'ruby/dot_net_deserialization/formatters'

puts MS::NRBF::DotNetDeserialization::generate("ls -al", :formatter => :SoapFormatter)
