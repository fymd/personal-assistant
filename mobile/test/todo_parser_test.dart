import 'package:flutter_test/flutter_test.dart';
import 'package:personal_assistant/features/ai/data/todo_parser.dart';
import 'package:personal_assistant/features/memo/data/memo_model.dart';
import 'package:personal_assistant/features/memo/presentation/memo_provider.dart';

void main() {
  test('parseTodoItems extracts numbered and bulleted items', () {
    const reply = '''
今日建议如下：
1. 完成项目提案初稿；
2、整理会议纪要。
- 回复客户邮件
* 健身 30 分钟
''';
    final items = parseTodoItems(reply);
    expect(items, [
      '完成项目提案初稿',
      '整理会议纪要',
      '回复客户邮件',
      '健身 30 分钟',
    ]);
  });

  test('MemoFilterX.matches respects completed and starred filters', () {
    final now = DateTime.now();
    final todo = Memo(id: '1', title: 'A', createdAt: now, updatedAt: now);
    final doneStarred = Memo(
      id: '2',
      title: 'B',
      completed: true,
      starred: true,
      createdAt: now,
      updatedAt: now,
    );

    expect(MemoFilter.all.matches(todo), isTrue);
    expect(MemoFilter.uncompleted.matches(todo), isTrue);
    expect(MemoFilter.completed.matches(todo), isFalse);
    expect(MemoFilter.starred.matches(doneStarred), isTrue);
    expect(MemoFilter.uncompleted.matches(doneStarred), isFalse);
  });
}
