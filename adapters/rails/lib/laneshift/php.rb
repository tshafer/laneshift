require_relative "rails"

module Laneshift
  # PHP unserialize(), enough for Laravel sessions. Anything it does not understand raises.
  # Objects become {"__class" => name, prop => value}; arrays become Hashes (sequential int keys: Arrays).
  class PHP
    Reference = Struct.new(:index) # r:/R: point at an earlier value; kept as a marker, never resolved

    def self.unserialize(string)
      parser = new(string)
      value = parser.value
      parser.done!
      value
    end

    def initialize(string)
      @s = string.b
      @i = 0
      @depth = 0
    end

    def done!
      fail!("trailing bytes") unless @i == @s.bytesize
    end

    def value
      type = take(1)
      return (expect(";") && nil) if type == "N"

      expect(":")
      case type
      when "b" then { "0" => false, "1" => true }.fetch(upto(";")) { fail!("bad bool") }
      when "i" then number { Integer(upto(";"), 10) }
      when "d" then float(upto(";"))
      when "s" then string.tap { expect(";") }
      when "E" then string.tap { expect(";") } # enum case, "Class:Case"
      when "r", "R" then Reference.new(number { Integer(upto(";"), 10) })
      when "a" then array
      when "O" then object
      else fail!("unsupported type #{type.inspect}")
      end
    end

    private
      def fail!(why) = raise(Error, "PHP unserialize: #{why} at byte #{@i}")

      def take(n)
        fail!("unexpected end") if n.negative? || @i + n > @s.bytesize
        @s.byteslice(@i, n).tap { @i += n }
      end

      def expect(c) = (take(c.bytesize) == c) || fail!("expected #{c.inspect}")

      def upto(c)
        stop = @s.index(c, @i) or fail!("unexpected end")
        take(stop - @i).tap { @i += 1 }
      end

      def number
        yield
      rescue ArgumentError
        fail!("bad number")
      end

      def float(text)
        { "INF" => Float::INFINITY, "-INF" => -Float::INFINITY, "NAN" => Float::NAN }.fetch(text) { number { Float(text) } }
      end

      # s:<bytes>:"..."
      def string
        length = number { Integer(upto(":"), 10) }
        expect('"')
        bytes = take(length)
        expect('"')
        text = bytes.dup.force_encoding(Encoding::UTF_8)
        text.valid_encoding? ? text : bytes
      end

      def pairs
        count = number { Integer(upto(":"), 10) }
        expect("{")
        fail!("nesting too deep") if (@depth += 1) > 64
        out = {}
        count.times { key = value; out[key] = value }
        expect("}")
        @depth -= 1
        out
      end

      def array
        hash = pairs
        hash.keys.each_with_index.all? { |k, i| k == i } ? hash.values : hash
      end

      def object
        length = number { Integer(upto(":"), 10) }
        expect('"')
        name = take(length).force_encoding(Encoding::UTF_8)
        expect('":')
        # private/protected props are "\0Class\0name" / "\0*\0name"
        pairs.to_h { |k, v| [ k.to_s.split("\0").last.to_s, v ] }.merge("__class" => name)
      end
  end
end
