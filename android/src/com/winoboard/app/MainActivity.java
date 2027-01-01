package com.winoboard.app;

import android.app.Activity;
import android.app.AlertDialog;
import android.content.Intent;
import android.content.SharedPreferences;
import android.content.res.Configuration;
import android.graphics.Color;
import android.graphics.Typeface;
import android.graphics.drawable.GradientDrawable;
import android.os.Build;
import android.os.Bundle;
import android.os.Handler;
import android.os.Looper;
import android.os.VibrationEffect;
import android.os.Vibrator;
import android.text.InputType;
import android.text.TextUtils;
import android.util.TypedValue;
import android.view.Gravity;
import android.view.KeyEvent;
import android.view.View;
import android.view.ViewGroup;
import android.view.Window;
import android.view.WindowInsets;
import android.view.WindowManager;
import android.view.inputmethod.EditorInfo;
import android.view.inputmethod.InputMethodManager;
import android.widget.Button;
import android.widget.CheckBox;
import android.widget.EditText;
import android.widget.LinearLayout;
import android.widget.ScrollView;
import android.widget.TextView;

import java.util.ArrayList;
import java.util.List;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;

public class MainActivity extends Activity {
    private static final String PREFS = "winoboard";
    private static final String KEY_HOST = "host";
    private static final String KEY_PORT = "port";
    private static final String KEY_NAME = "pc_name";
    private static final String KEY_AUTO_ENTER = "auto_enter";
    private static final String KEY_AUTO_CLEAR = "auto_clear";
    private static final String KEY_ENTER_SENDS = "enter_sends";
    private static final String KEY_KEEP_AWAKE = "keep_awake";
    private static final String KEY_VIBRATE = "vibrate";

    private SharedPreferences prefs;
    private ExecutorService io;
    private Handler mainHandler;
    private Vibrator vibrator;

    private String host = "";
    private int port = NetClient.DEFAULT_PORT;
    private String pcName = "";
    private boolean connected = false;
    private boolean autoEnter = false;
    private boolean autoClear = true;
    private boolean enterSends = true;
    private boolean keepAwake = false;
    private boolean vibrateOnSend = true;
    private long lastSendAt = 0;

    private final List<String> recent = new ArrayList<>();

    // Theme colors
    private int cBg, cSurface, cSurface2, cBorder, cText, cMuted, cBrand, cOk, cWarn, cErr;

    private LinearLayout root;
    private View statusDot;
    private TextView statusText;
    private LinearLayout recentList;
    private ScrollView recentScroll;
    private TextView emptyHint;
    private TextView autoEnterChip;
    private TextView feedbackView;
    private EditText input;

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);

        prefs = getSharedPreferences(PREFS, MODE_PRIVATE);
        host = prefs.getString(KEY_HOST, "");
        port = prefs.getInt(KEY_PORT, NetClient.DEFAULT_PORT);
        pcName = prefs.getString(KEY_NAME, "");
        autoEnter = prefs.getBoolean(KEY_AUTO_ENTER, false);
        autoClear = prefs.getBoolean(KEY_AUTO_CLEAR, true);
        enterSends = prefs.getBoolean(KEY_ENTER_SENDS, true);
        keepAwake = prefs.getBoolean(KEY_KEEP_AWAKE, false);
        vibrateOnSend = prefs.getBoolean(KEY_VIBRATE, true);

        io = Executors.newSingleThreadExecutor();
        mainHandler = new Handler(Looper.getMainLooper());
        vibrator = (Vibrator) getSystemService(VIBRATOR_SERVICE);

        initPalette();
        applyWindowChrome();
        buildUI();
        applyKeepAwake();
        handleShareIntent(getIntent());
    }

    @Override
    protected void onNewIntent(Intent intent) {
        super.onNewIntent(intent);
        setIntent(intent);
        handleShareIntent(intent);
    }

    @Override
    protected void onResume() {
        super.onResume();
        checkOrDiscover(false);
        focusInputWithKeyboard();
    }

    @Override
    protected void onDestroy() {
        if (io != null) {
            io.shutdownNow();
        }
        super.onDestroy();
    }

    private void initPalette() {
        int night = getResources().getConfiguration().uiMode & Configuration.UI_MODE_NIGHT_MASK;
        boolean dark = (night == Configuration.UI_MODE_NIGHT_YES);
        if (dark) {
            cBg = Color.parseColor("#0F172A");
            cSurface = Color.parseColor("#1E293B");
            cSurface2 = Color.parseColor("#334155");
            cBorder = Color.parseColor("#334155");
            cText = Color.parseColor("#F8FAFC");
            cMuted = Color.parseColor("#94A3B8");
            cBrand = Color.parseColor("#3B82F6");
            cOk = Color.parseColor("#4ADE80");
            cWarn = Color.parseColor("#FBBF24");
            cErr = Color.parseColor("#F87171");
        } else {
            cBg = Color.parseColor("#F1F5F9");
            cSurface = Color.parseColor("#FFFFFF");
            cSurface2 = Color.parseColor("#E2E8F0");
            cBorder = Color.parseColor("#CBD5E1");
            cText = Color.parseColor("#0F172A");
            cMuted = Color.parseColor("#475569");
            cBrand = Color.parseColor("#2563EB");
            cOk = Color.parseColor("#16A34A");
            cWarn = Color.parseColor("#D97706");
            cErr = Color.parseColor("#DC2626");
        }
    }

    private void applyWindowChrome() {
        Window w = getWindow();
        if (Build.VERSION.SDK_INT >= 30) {
            w.setDecorFitsSystemWindows(false);
        }
        w.setSoftInputMode(WindowManager.LayoutParams.SOFT_INPUT_STATE_ALWAYS_VISIBLE
                | WindowManager.LayoutParams.SOFT_INPUT_ADJUST_RESIZE);
    }

    private int dp(int value) {
        return Math.round(TypedValue.applyDimension(
                TypedValue.COMPLEX_UNIT_DIP, value, getResources().getDisplayMetrics()));
    }

    private GradientDrawable rounded(int fill, int stroke, int radiusDp) {
        GradientDrawable d = new GradientDrawable();
        d.setColor(fill);
        d.setCornerRadius(dp(radiusDp));
        if (stroke != 0) {
            d.setStroke(dp(1), stroke);
        }
        return d;
    }

    private void buildUI() {
        root = new LinearLayout(this);
        root.setOrientation(LinearLayout.VERTICAL);
        root.setBackgroundColor(cBg);

        root.setOnApplyWindowInsetsListener((v, insets) -> {
            int l, t, r, b;
            if (Build.VERSION.SDK_INT >= 30) {
                android.graphics.Insets sys = insets.getInsets(
                        WindowInsets.Type.systemBars() | WindowInsets.Type.ime());
                l = sys.left;
                t = sys.top;
                r = sys.right;
                b = sys.bottom;
            } else {
                l = insets.getSystemWindowInsetLeft();
                t = insets.getSystemWindowInsetTop();
                r = insets.getSystemWindowInsetRight();
                b = insets.getSystemWindowInsetBottom();
            }
            v.setPadding(l, t, r, b);
            return insets;
        });

        // Header bar
        LinearLayout header = new LinearLayout(this);
        header.setOrientation(LinearLayout.HORIZONTAL);
        header.setGravity(Gravity.CENTER_VERTICAL);
        header.setBackgroundColor(cSurface);
        header.setPadding(dp(16), dp(10), dp(10), dp(10));

        LinearLayout statusTap = new LinearLayout(this);
        statusTap.setOrientation(LinearLayout.HORIZONTAL);
        statusTap.setGravity(Gravity.CENTER_VERTICAL);
        statusTap.setMinimumHeight(dp(40));
        statusTap.setOnClickListener(v -> showConnectDialog());

        statusDot = new View(this);
        statusDot.setBackground(rounded(cWarn, 0, 99));
        LinearLayout.LayoutParams dotLp = new LinearLayout.LayoutParams(dp(10), dp(10));
        dotLp.setMarginEnd(dp(10));
        statusTap.addView(statusDot, dotLp);

        LinearLayout titleCol = new LinearLayout(this);
        titleCol.setOrientation(LinearLayout.VERTICAL);

        TextView appTitle = new TextView(this);
        appTitle.setText("Winoboard");
        appTitle.setTextColor(cText);
        appTitle.setTextSize(TypedValue.COMPLEX_UNIT_SP, 16);
        appTitle.setTypeface(Typeface.DEFAULT_BOLD);
        titleCol.addView(appTitle);

        statusText = new TextView(this);
        statusText.setText("Searching PC...");
        statusText.setTextColor(cMuted);
        statusText.setTextSize(TypedValue.COMPLEX_UNIT_SP, 12);
        statusText.setSingleLine(true);
        statusText.setEllipsize(TextUtils.TruncateAt.END);
        titleCol.addView(statusText);

        statusTap.addView(titleCol, new LinearLayout.LayoutParams(
                ViewGroup.LayoutParams.WRAP_CONTENT, ViewGroup.LayoutParams.WRAP_CONTENT));
        header.addView(statusTap, new LinearLayout.LayoutParams(
                0, ViewGroup.LayoutParams.WRAP_CONTENT, 1f));

        TextView findBtn = makeHeaderIcon("⟳", "Find PC");
        findBtn.setOnClickListener(v -> checkOrDiscover(true));
        header.addView(findBtn);

        TextView cfgBtn = makeHeaderIcon("⚙", "Settings");
        cfgBtn.setOnClickListener(v -> showConnectDialog());
        header.addView(cfgBtn);

        root.addView(header, new LinearLayout.LayoutParams(
                ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));

        View divider = new View(this);
        divider.setBackgroundColor(cBorder);
        root.addView(divider, new LinearLayout.LayoutParams(
                ViewGroup.LayoutParams.MATCH_PARENT, dp(1)));

        // Recent messages area
        recentScroll = new ScrollView(this);
        recentScroll.setFillViewport(true);
        recentList = new LinearLayout(this);
        recentList.setOrientation(LinearLayout.VERTICAL);
        recentList.setGravity(Gravity.BOTTOM);
        recentList.setPadding(dp(12), dp(8), dp(12), dp(8));

        emptyHint = new TextView(this);
        emptyHint.setText("बोलो या लिखो और Enter दबाओ —\nसीधा Windows में पेस्ट हो जाएगा।");
        emptyHint.setTextColor(cMuted);
        emptyHint.setTextSize(TypedValue.COMPLEX_UNIT_SP, 14);
        emptyHint.setGravity(Gravity.CENTER);
        emptyHint.setPadding(dp(16), dp(24), dp(16), dp(24));
        recentList.addView(emptyHint, new LinearLayout.LayoutParams(
                ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));

        recentScroll.addView(recentList, new ViewGroup.LayoutParams(
                ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));
        root.addView(recentScroll, new LinearLayout.LayoutParams(
                ViewGroup.LayoutParams.MATCH_PARENT, 0, 1f));

        // Slim quick toolbar
        LinearLayout toolbar = new LinearLayout(this);
        toolbar.setOrientation(LinearLayout.HORIZONTAL);
        toolbar.setGravity(Gravity.CENTER_VERTICAL);
        toolbar.setPadding(dp(12), dp(4), dp(12), dp(4));

        autoEnterChip = new TextView(this);
        autoEnterChip.setTextSize(TypedValue.COMPLEX_UNIT_SP, 12);
        autoEnterChip.setGravity(Gravity.CENTER);
        autoEnterChip.setPadding(dp(12), dp(8), dp(12), dp(8));
        autoEnterChip.setMinimumHeight(dp(40));
        autoEnterChip.setOnClickListener(v -> {
            autoEnter = !autoEnter;
            prefs.edit().putBoolean(KEY_AUTO_ENTER, autoEnter).apply();
            updateAutoEnterChip();
        });
        updateAutoEnterChip();
        toolbar.addView(autoEnterChip, new LinearLayout.LayoutParams(
                ViewGroup.LayoutParams.WRAP_CONTENT, ViewGroup.LayoutParams.WRAP_CONTENT));

        View spacer = new View(this);
        toolbar.addView(spacer, new LinearLayout.LayoutParams(0, 1, 1f));

        toolbar.addView(makeKeyChip("↶", "Undo on PC", "undo"));
        toolbar.addView(makeKeyChip("⌫", "Backspace on PC", "backspace"));
        toolbar.addView(makeKeyChip("↵", "Enter on PC", "enter"));

        root.addView(toolbar, new LinearLayout.LayoutParams(
                ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));

        // Bottom composer
        LinearLayout composer = new LinearLayout(this);
        composer.setOrientation(LinearLayout.HORIZONTAL);
        composer.setGravity(Gravity.BOTTOM);
        composer.setPadding(dp(12), dp(4), dp(12), dp(6));

        input = new EditText(this);
        input.setHint("बोलो या लिखो... (Hindi / English / 😊)");
        input.setHintTextColor(cMuted);
        input.setTextColor(cText);
        input.setTextSize(TypedValue.COMPLEX_UNIT_SP, 16);
        input.setBackground(rounded(cSurface, cBorder, 14));
        input.setPadding(dp(14), dp(12), dp(14), dp(12));
        input.setMinHeight(dp(50));
        input.setMaxLines(5);
        input.setHorizontallyScrolling(false);
        input.setSingleLine(false);
        applyInputBehavior();

        input.setOnEditorActionListener((v, actionId, event) -> {
            if (!enterSends) return false;
            boolean isSendAction = (actionId == EditorInfo.IME_ACTION_SEND
                    || actionId == EditorInfo.IME_ACTION_DONE);
            boolean isEnterKey = (event != null
                    && event.getKeyCode() == KeyEvent.KEYCODE_ENTER
                    && event.getAction() == KeyEvent.ACTION_DOWN);
            if (isSendAction || isEnterKey) {
                sendCurrentText();
                return true;
            }
            return false;
        });

        input.setOnKeyListener((v, keyCode, event) -> {
            if (enterSends && keyCode == KeyEvent.KEYCODE_ENTER
                    && event.getAction() == KeyEvent.ACTION_DOWN
                    && !event.isShiftPressed()) {
                sendCurrentText();
                return true;
            }
            return false;
        });

        LinearLayout.LayoutParams inputLp = new LinearLayout.LayoutParams(
                0, ViewGroup.LayoutParams.WRAP_CONTENT, 1f);
        inputLp.setMarginEnd(dp(8));
        composer.addView(input, inputLp);

        Button sendBtn = new Button(this);
        sendBtn.setText("➤");
        sendBtn.setAllCaps(false);
        sendBtn.setTextColor(Color.WHITE);
        sendBtn.setTextSize(TypedValue.COMPLEX_UNIT_SP, 18);
        sendBtn.setBackground(rounded(cBrand, 0, 14));
        sendBtn.setContentDescription("Send to Windows");
        sendBtn.setPadding(0, 0, 0, 0);
        sendBtn.setOnClickListener(v -> sendCurrentText());
        composer.addView(sendBtn, new LinearLayout.LayoutParams(dp(52), dp(50)));

        root.addView(composer, new LinearLayout.LayoutParams(
                ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));

        feedbackView = new TextView(this);
        feedbackView.setTextColor(cMuted);
        feedbackView.setTextSize(TypedValue.COMPLEX_UNIT_SP, 11);
        feedbackView.setPadding(dp(16), 0, dp(16), dp(8));
        feedbackView.setMinHeight(dp(18));
        root.addView(feedbackView, new LinearLayout.LayoutParams(
                ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));

        setContentView(root);
    }

    private void applyInputBehavior() {
        if (input == null) return;
        if (enterSends) {
            input.setRawInputType(InputType.TYPE_CLASS_TEXT | InputType.TYPE_TEXT_FLAG_CAP_SENTENCES);
            input.setImeOptions(EditorInfo.IME_ACTION_SEND);
            input.setImeActionLabel("Send", EditorInfo.IME_ACTION_SEND);
        } else {
            input.setInputType(InputType.TYPE_CLASS_TEXT
                    | InputType.TYPE_TEXT_FLAG_CAP_SENTENCES
                    | InputType.TYPE_TEXT_FLAG_MULTI_LINE);
            input.setImeOptions(EditorInfo.IME_ACTION_NONE);
            input.setImeActionLabel(null, EditorInfo.IME_ACTION_NONE);
        }
    }

    private void applyKeepAwake() {
        if (keepAwake) {
            getWindow().addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON);
        } else {
            getWindow().clearFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON);
        }
    }

    private TextView makeHeaderIcon(String glyph, String desc) {
        TextView tv = new TextView(this);
        tv.setText(glyph);
        tv.setTextColor(cText);
        tv.setTextSize(TypedValue.COMPLEX_UNIT_SP, 19);
        tv.setGravity(Gravity.CENTER);
        tv.setContentDescription(desc);
        tv.setMinimumWidth(dp(44));
        tv.setMinimumHeight(dp(44));
        return tv;
    }

    private TextView makeKeyChip(String label, String desc, String keyName) {
        TextView tv = new TextView(this);
        tv.setText(label);
        tv.setTextColor(cText);
        tv.setTextSize(TypedValue.COMPLEX_UNIT_SP, 16);
        tv.setGravity(Gravity.CENTER);
        tv.setContentDescription(desc);
        tv.setBackground(rounded(cSurface, cBorder, 10));
        tv.setMinWidth(dp(44));
        tv.setMinHeight(dp(40));
        LinearLayout.LayoutParams lp = new LinearLayout.LayoutParams(
                dp(46), dp(40));
        lp.setMarginStart(dp(6));
        tv.setLayoutParams(lp);
        tv.setOnClickListener(v -> sendKeyAction(keyName));
        return tv;
    }

    private void updateAutoEnterChip() {
        if (autoEnter) {
            autoEnterChip.setText("Auto-Enter: ON");
            autoEnterChip.setTextColor(Color.WHITE);
            autoEnterChip.setBackground(rounded(cBrand, 0, 10));
        } else {
            autoEnterChip.setText("Auto-Enter: OFF");
            autoEnterChip.setTextColor(cMuted);
            autoEnterChip.setBackground(rounded(cSurface, cBorder, 10));
        }
    }

    private void setStatus(int color, String msg) {
        statusDot.setBackground(rounded(color, 0, 99));
        statusText.setText(msg);
    }

    private void setFeedback(String msg, int color) {
        feedbackView.setText(msg);
        feedbackView.setTextColor(color);
    }

    private void tickHaptic() {
        if (!vibrateOnSend || vibrator == null || !vibrator.hasVibrator()) return;
        try {
            vibrator.vibrate(VibrationEffect.createOneShot(14, VibrationEffect.DEFAULT_AMPLITUDE));
        } catch (Exception ignored) {}
    }

    private void focusInputWithKeyboard() {
        mainHandler.postDelayed(() -> {
            if (input == null) return;
            input.requestFocus();
            InputMethodManager imm = (InputMethodManager) getSystemService(INPUT_METHOD_SERVICE);
            if (imm != null) {
                imm.showSoftInput(input, InputMethodManager.SHOW_IMPLICIT);
            }
        }, 120);
    }

    private void handleShareIntent(Intent intent) {
        if (intent == null) return;
        if (Intent.ACTION_SEND.equals(intent.getAction()) && "text/plain".equals(intent.getType())) {
            String shared = intent.getStringExtra(Intent.EXTRA_TEXT);
            if (shared != null && !shared.isEmpty() && input != null) {
                input.setText(shared);
                input.setSelection(shared.length());
            }
        }
    }

    private void checkOrDiscover(boolean forceRediscover) {
        setStatus(cWarn, forceRediscover ? "Searching PC on Wi-Fi..." : (host.isEmpty() ? "Searching PC..." : "Connecting..."));
        final String curHost = host;
        final int curPort = port;
        io.execute(() -> {
            if (!forceRediscover && !curHost.isEmpty()) {
                String name = NetClient.ping(curHost, curPort);
                if (name != null) {
                    savePC(curHost, curPort, name);
                    mainHandler.post(() -> setStatus(cOk, "Connected · " + name + " (" + curHost + ")"));
                    return;
                }
            }
            List<NetClient.DiscoveredPC> pcs = NetClient.discoverPCs(this);
            if (!pcs.isEmpty()) {
                NetClient.DiscoveredPC pc = pcs.get(0);
                savePC(pc.ip, pc.port, pc.name);
                mainHandler.post(() -> {
                    setStatus(cOk, "Connected · " + pc.name + " (" + pc.ip + ")");
                    setFeedback("", cMuted);
                });
            } else {
                mainHandler.post(() -> {
                    connected = false;
                    if (host.isEmpty()) {
                        setStatus(cErr, "PC not found — tap to enter IP");
                    } else {
                        setStatus(cErr, "Offline · " + host + " (tap to change)");
                    }
                });
            }
        });
    }

    private void savePC(String ip, int p, String name) {
        host = ip;
        port = p;
        pcName = name;
        connected = true;
        prefs.edit()
                .putString(KEY_HOST, ip)
                .putInt(KEY_PORT, p)
                .putString(KEY_NAME, name)
                .apply();
    }

    private void sendCurrentText() {
        long now = System.currentTimeMillis();
        if (now - lastSendAt < 180) return;

        final String text = input.getText().toString();
        if (text.isEmpty()) return;
        lastSendAt = now;

        sendTextInternal(text, true);
    }

    private void sendTextInternal(String text, boolean fromInput) {
        if (host.isEmpty()) {
            setFeedback("PC not found yet — searching...", cWarn);
            checkOrDiscover(true);
            return;
        }
        final String targetHost = host;
        final int targetPort = port;
        final boolean pressEnter = autoEnter;
        io.execute(() -> {
            boolean ok = NetClient.sendText(targetHost, targetPort, text, pressEnter);
            if (!ok) {
                // Retry once after quick auto-discovery in case IP changed.
                List<NetClient.DiscoveredPC> pcs = NetClient.discoverPCs(this);
                if (!pcs.isEmpty()) {
                    NetClient.DiscoveredPC pc = pcs.get(0);
                    savePC(pc.ip, pc.port, pc.name);
                    ok = NetClient.sendText(pc.ip, pc.port, text, pressEnter);
                }
            }
            final boolean success = ok;
            mainHandler.post(() -> {
                if (success) {
                    tickHaptic();
                    if (fromInput && autoClear) {
                        input.setText("");
                    }
                    addRecent(text);
                    setStatus(cOk, "Connected · " + (pcName.isEmpty() ? host : pcName) + " (" + host + ")");
                    setFeedback("Pasted ✓", cOk);
                } else {
                    connected = false;
                    setStatus(cErr, "Disconnected · tap to connect");
                    setFeedback("Send failed — check PC & Wi-Fi", cErr);
                }
            });
        });
    }

    private void sendKeyAction(String key) {
        if (host.isEmpty()) {
            checkOrDiscover(true);
            return;
        }
        final String targetHost = host;
        final int targetPort = port;
        io.execute(() -> {
            boolean ok = NetClient.sendKey(targetHost, targetPort, key);
            mainHandler.post(() -> {
                if (ok) {
                    tickHaptic();
                } else {
                    setFeedback("Action failed — check Wi-Fi", cErr);
                }
            });
        });
    }

    private void addRecent(String text) {
        recent.remove(text);
        recent.add(0, text);
        if (recent.size() > 8) {
            recent.remove(recent.size() - 1);
        }
        renderRecent();
    }

    private void renderRecent() {
        recentList.removeAllViews();
        if (recent.isEmpty()) {
            recentList.addView(emptyHint);
            return;
        }
        for (int i = recent.size() - 1; i >= 0; i--) {
            final String item = recent.get(i);
            TextView tv = new TextView(this);
            tv.setText(item);
            tv.setTextColor(cText);
            tv.setTextSize(TypedValue.COMPLEX_UNIT_SP, 14);
            tv.setBackground(rounded(cSurface, cBorder, 12));
            tv.setPadding(dp(12), dp(10), dp(12), dp(10));
            tv.setMinimumHeight(dp(44));
            tv.setGravity(Gravity.CENTER_VERTICAL);
            LinearLayout.LayoutParams lp = new LinearLayout.LayoutParams(
                    ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT);
            lp.topMargin = dp(6);
            tv.setOnClickListener(v -> sendTextInternal(item, false));
            tv.setOnLongClickListener(v -> {
                input.setText(item);
                input.setSelection(item.length());
                focusInputWithKeyboard();
                return true;
            });
            recentList.addView(tv, lp);
        }
        recentScroll.post(() -> recentScroll.fullScroll(View.FOCUS_DOWN));
    }

    private void showConnectDialog() {
        LinearLayout box = new LinearLayout(this);
        box.setOrientation(LinearLayout.VERTICAL);
        box.setPadding(dp(20), dp(12), dp(20), dp(4));

        TextView label = new TextView(this);
        label.setText("PC IP Address (same Wi-Fi / Hotspot):");
        label.setTextSize(TypedValue.COMPLEX_UNIT_SP, 13);
        box.addView(label);

        EditText ipEdit = new EditText(this);
        ipEdit.setHint("e.g. 192.168.1.5");
        ipEdit.setText(host);
        ipEdit.setSingleLine(true);
        ipEdit.setInputType(InputType.TYPE_CLASS_TEXT | InputType.TYPE_TEXT_VARIATION_URI);
        box.addView(ipEdit);

        CheckBox cbEnterSends = new CheckBox(this);
        cbEnterSends.setText("Enter key sends immediately");
        cbEnterSends.setChecked(enterSends);
        box.addView(cbEnterSends);

        CheckBox cbClear = new CheckBox(this);
        cbClear.setText("Clear text box after send");
        cbClear.setChecked(autoClear);
        box.addView(cbClear);

        CheckBox cbAwake = new CheckBox(this);
        cbAwake.setText("Keep screen on");
        cbAwake.setChecked(keepAwake);
        box.addView(cbAwake);

        CheckBox cbVibrate = new CheckBox(this);
        cbVibrate.setText("Vibrate on send");
        cbVibrate.setChecked(vibrateOnSend);
        box.addView(cbVibrate);

        new AlertDialog.Builder(this)
                .setTitle("Winoboard Settings")
                .setView(box)
                .setPositiveButton("Save & Connect", (d, which) -> {
                    enterSends = cbEnterSends.isChecked();
                    autoClear = cbClear.isChecked();
                    keepAwake = cbAwake.isChecked();
                    vibrateOnSend = cbVibrate.isChecked();
                    prefs.edit()
                            .putBoolean(KEY_ENTER_SENDS, enterSends)
                            .putBoolean(KEY_AUTO_CLEAR, autoClear)
                            .putBoolean(KEY_KEEP_AWAKE, keepAwake)
                            .putBoolean(KEY_VIBRATE, vibrateOnSend)
                            .apply();
                    applyInputBehavior();
                    applyKeepAwake();

                    String typed = ipEdit.getText().toString().trim();
                    if (!typed.isEmpty()) {
                        if (typed.startsWith("http://")) typed = typed.substring(7);
                        if (typed.contains("/")) typed = typed.substring(0, typed.indexOf('/'));
                        int colon = typed.indexOf(':');
                        if (colon > 0) {
                            try {
                                port = Integer.parseInt(typed.substring(colon + 1));
                            } catch (NumberFormatException ignored) {
                                port = NetClient.DEFAULT_PORT;
                            }
                            typed = typed.substring(0, colon);
                        } else {
                            port = NetClient.DEFAULT_PORT;
                        }
                        host = typed;
                        prefs.edit().putString(KEY_HOST, host).putInt(KEY_PORT, port).apply();
                        checkOrDiscover(false);
                    } else {
                        checkOrDiscover(true);
                    }
                    focusInputWithKeyboard();
                })
                .setNeutralButton("Auto-Find", (d, which) -> {
                    checkOrDiscover(true);
                    focusInputWithKeyboard();
                })
                .setNegativeButton("Cancel", (d, which) -> focusInputWithKeyboard())
                .show();
    }
}
