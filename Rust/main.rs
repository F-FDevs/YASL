use yasl::{loads, dumps};

fn main() {
    let src = r#"
>> root level comment <<
name    : myapp
port    : 8080

defaults : &base {
  timeout : 30
}

prod : *base
"#;

    let doc = loads(src).expect("Failed to parse");
    println!("{}", dumps(&doc));
}