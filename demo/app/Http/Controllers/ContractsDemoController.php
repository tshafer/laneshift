<?php

namespace App\Http\Controllers;

use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Laneshift\Contracts\Differ;
use Laneshift\Contracts\OpenApi;
use Laneshift\Contracts\Reader;
use Laneshift\Contracts\Tester;

/** /demo/contracts: the billing contract, what was generated from it, the cross-lane matrix and "break the contract". */
class ContractsDemoController extends Controller
{
    private const OPS = [
        'billing.invoice.find' => ['FindInvoice.php', 'FindInvoice'],
        'billing.invoice.list' => ['ListInvoices.php', 'ListInvoices'],
        'billing.invoice.create' => ['CreateInvoice.php', 'CreateInvoice'],
    ];

    public function index()
    {
        return view('demo.contracts', ['ops' => array_keys(self::OPS)]);
    }

    public function data(Request $r): JsonResponse
    {
        $id = (string) $r->query('op', 'billing.invoice.find');
        abort_unless(isset(self::OPS[$id]), 404);
        [$file, $name] = self::OPS[$id];
        $op = Reader::read((array) config('laneshift'))['operations'][$id];
        $rust = (string) file_get_contents(config('laneshift.contracts.rust'));
        $go = (string) file_get_contents(config('laneshift.contracts.go'));
        $doc = json_decode((string) file_get_contents(config('laneshift.contracts.out').'/openapi.json'), true);
        $schemas = array_intersect_key($doc['components']['schemas'], array_flip([$op['request'], $op['response']]));
        $oaPath = $doc['paths'][$op['path']][strtolower($op['method'])];

        return response()->json([
            'id' => $id, 'method' => $op['method'], 'path' => $op['path'],
            'php' => $this->read(app_path("Contracts/Billing/$file")),
            'schema' => json_encode(['paths' => [$op['path'] => [strtolower($op['method']) => $oaPath]], 'components' => ['schemas' => $schemas]], JSON_PRETTY_PRINT | JSON_UNESCAPED_SLASHES),
            'rust' => $this->rust($rust, $id, $op),
            'go' => $this->go($go, $name, $op),
            'formrequest' => $this->read(app_path("Http/Requests/Contracts/{$name}Request.php")),
        ]);
    }

    /** The cross-lane matrix, run for real: every case over HTTP through the proxy, once per lane. */
    public function matrix(): JsonResponse
    {
        $base = 'http://'.config('laneshift.proxy.listen');
        $model = Reader::read((array) config('laneshift'));

        return response()->json(Tester::run($model, $base, ['php', 'rust', 'go'], config('laneshift.contracts.out').'/fixtures'));
    }

    /** Three ways to break the contract; the same Differ `laneshift:contracts:diff` runs, against the committed schema. */
    public function breakIt(Request $r): JsonResponse
    {
        $old = json_decode((string) file_get_contents(config('laneshift.contracts.out').'/openapi.json'), true);
        $what = (string) $r->input('change', 'rename');
        $new = $this->mutate($old, $what);
        $findings = Differ::diff($old, $new);

        return response()->json(['change' => $what, 'findings' => $findings, 'breaking' => Differ::breaking($findings), 'exit' => Differ::breaking($findings) ? 1 : 0]);
    }

    /** @return array the committed schema with one breaking edit applied */
    private function mutate(array $doc, string $what): array
    {
        $s = &$doc['components']['schemas'];
        $post = &$doc['paths']['/api/billing/invoices']['post'];
        switch ($what) {
            case 'rename': // total_cents -> total in the find response
                $p = &$s['FindInvoiceResponse'];
                $p['properties']['total'] = $p['properties']['total_cents'];
                unset($p['properties']['total_cents']);
                $p['required'] = array_map(fn ($f) => $f === 'total_cents' ? 'total' : $f, $p['required']);
                break;
            case 'required': // a new required request field
                $s['CreateInvoiceRequest']['properties']['po_number'] = ['type' => 'string', 'x-laneshift-rules' => 'required|string'];
                $s['CreateInvoiceRequest']['required'][] = 'po_number';
                break;
            case 'status': // 201 -> 200
                $post['responses']['200'] = $post['responses']['201'];
                unset($post['responses']['201']);
                $post['x-laneshift']['status'] = 200;
                break;
            default:
                abort(422);
        }

        return $doc;
    }

    private function read(string $path): string
    {
        return is_file($path) ? (string) file_get_contents($path) : '';
    }

    private function rust(string $src, string $id, array $op): string
    {
        $out = [];
        foreach ([$op['request'], $op['response']] as $t) {
            preg_match('/(#\[derive[^\n]*\n)?pub struct '.$t.' \{.*?\n\}\n/s', $src, $m) && $out[] = rtrim($m[0]);
        }
        if (preg_match('/\/\/ --- '.preg_quote($id, '/').':.*?(?=\n\/\/ --- |\z)/s', $src, $m)) {
            // the Spec table is plumbing; show the vocabulary, the trait and the registration helper
            $out[] = trim(preg_replace('/static [A-Z_]+_SPEC: Spec = Spec \{.*?\n\};\n/s', '', $m[0]));
        }

        return implode("\n\n", $out);
    }

    private function go(string $src, string $name, array $op): string
    {
        $out = [];
        foreach ([$op['request'], $op['response']] as $t) {
            preg_match('/type '.$t.' struct \{.*?\n\}\n/s', $src, $m) && $out[] = rtrim($m[0]);
        }
        preg_match_all('/^var Err\w+ = &ContractError\{[^\n]*\n/m', $src, $errs);
        foreach ($op['errors'] as $e) {
            foreach ($errs[0] as $line) {
                str_contains($line, '"'.$e['code'].'"') && $out[] = rtrim($line);
            }
        }
        foreach (['/type '.$name.' interface \{.*?\n\}\n/s', '/func Register'.$name.'\(.*?\n\}\n/s'] as $re) {
            preg_match($re, $src, $m) && $out[] = rtrim($m[0]);
        }

        return implode("\n\n", $out);
    }
}
